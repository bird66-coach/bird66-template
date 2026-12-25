package core

import (
	"embed"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The three documents an operator writes for their members (Appendix C, Content): the member
// terms, the privacy notice and the suitability statement. Each is one text, and none may be
// published while it is still a draft.

const (
	KindMemberTerms          Kind = "member_terms"
	KindPrivacyNotice        Kind = "privacy_notice"
	KindSuitabilityStatement Kind = "suitability_statement"
)

// The documents' fields, which bear their kinds' names.
const (
	FieldMemberTerms          = string(KindMemberTerms)
	FieldPrivacyNotice        = string(KindPrivacyNotice)
	FieldSuitabilityStatement = string(KindSuitabilityStatement)
)

// The most characters a document may hold. The longest, each character of four bytes, fits in
// one request to the console.
const (
	MaxMemberTerms          = 15_000
	MaxPrivacyNotice        = 15_000
	MaxSuitabilityStatement = 4_000
)

const (
	// FaultStillADraft is a document that has the word DRAFT in capitals or a square bracket
	// in it, as the scaffold's own drafts do.
	FaultStillADraft ShapeFault = "still_a_draft"
	// FaultRequired is a document of nothing, or of no letter.
	FaultRequired ShapeFault = "required"
)

var documentBounds = map[Kind]int{
	KindMemberTerms:          MaxMemberTerms,
	KindPrivacyNotice:        MaxPrivacyNotice,
	KindSuitabilityStatement: MaxSuitabilityStatement,
}

// MemberDocumentText is a document as it is stored, without the newline its file ends in.
func MemberDocumentText(text string) string { return strings.TrimRightFunc(text, unicode.IsSpace) }

// MemberDocumentShape holds a document to its form: its encoding, its bound once its trailing
// whitespace is trimmed, line feeds and no other control character, at least one letter, and
// nothing left of a draft. The readers hold a stored file to the same, so that a snapshot made
// by hand cannot carry a draft to a member.
func MemberDocumentShape(kind Kind, text string) error {
	most, ok := documentBounds[kind]
	if !ok {
		return fmt.Errorf("%w: %q is not a member document", ErrKindValue, kind)
	}
	if !utf8.ValidString(text) {
		return FaultNotUTF8
	}
	if err := textShape(MemberDocumentText(text), most, true); err != nil {
		return err
	}
	switch {
	case strings.ContainsFunc(text, func(r rune) bool { return unicode.IsControl(r) && r != '\n' }):
		return FaultControlCharacter
	case !strings.ContainsFunc(text, unicode.IsLetter):
		return FaultRequired
	case strings.ContainsAny(text, "[]"), holdsDraft(text):
		return FaultStillADraft
	}
	return nil
}

// holdsDraft reports whether a text has the word DRAFT in it, in capitals and with no letter
// beside it.
func holdsDraft(text string) bool {
	const word = "DRAFT"
	for rest := text; ; {
		i := strings.Index(rest, word)
		if i < 0 {
			return false
		}
		before, _ := utf8.DecodeLastRuneInString(rest[:i])
		rest = rest[i+len(word):]
		after, _ := utf8.DecodeRuneInString(rest)
		if !unicode.IsLetter(before) && !unicode.IsLetter(after) {
			return true
		}
	}
}

// readMemberDocument takes the bytes a save of the document would have stored and no others.
func readMemberDocument(p ContentPath, body []byte) (any, error) {
	text := MemberDocumentText(string(body))
	if err := MemberDocumentShape(p.Kind, string(body)); err != nil {
		var fault ShapeFault
		if errors.As(err, &fault) {
			return nil, fmt.Errorf("%w: %s: %w", ErrKindValue, p.Path, fault)
		}
		return nil, err
	}
	if err := ownForm(p.Kind, text, body); err != nil {
		return nil, err
	}
	return text, nil
}

// MemberDocuments are the texts a member reads that the operator wrote, each empty while the
// snapshot holds none.
type MemberDocuments struct {
	Purpose       string // the intended-purpose statement, shown above the terms
	Terms         string
	PrivacyNotice string
	Suitability   string
}

// SnapshotMemberDocuments are the ones a snapshot's files hold. A file that does not read is
// an error, and never "none".
func SnapshotMemberDocuments(files map[string][]byte) (MemberDocuments, error) {
	d := MemberDocuments{Purpose: PurposeText(string(files[PathIntendedPurpose]))}
	for path, into := range map[string]*string{
		PathMemberTerms: &d.Terms, PathPrivacyNotice: &d.PrivacyNotice, PathSuitabilityStatement: &d.Suitability,
	} {
		body, ok := files[path]
		if !ok {
			continue
		}
		p, err := contentPath(path)
		if err != nil {
			return MemberDocuments{}, err
		}
		value, err := p.Read(p, body)
		if err != nil {
			return MemberDocuments{}, err
		}
		*into = value.(string)
	}
	return d, nil
}

//go:embed documents/*.txt
var draftFiles embed.FS

// The scaffold's drafts, one for each document. Each has gaps for the operator to fill, and is
// refused as it stands.
var (
	draftMemberTerms          = draftFile("member-terms.txt")
	draftPrivacyNotice        = draftFile("privacy-notice.txt")
	draftSuitabilityStatement = draftFile("suitability-statement.txt")
)

func draftFile(name string) string {
	body, err := draftFiles.ReadFile("documents/" + name)
	if err != nil {
		panic(err)
	}
	return MemberDocumentText(string(body))
}

// DraftDocuments are the texts an operator starts from. No member is shown one.
func DraftDocuments() MemberDocuments {
	return MemberDocuments{Terms: draftMemberTerms, PrivacyNotice: draftPrivacyNotice, Suitability: draftSuitabilityStatement}
}
