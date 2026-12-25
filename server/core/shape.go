package core

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// ShapeFault is why a value cannot be stored whatever it says: it is not of its field's
// form. It is one fixed word and carries nothing of the value, so it can be shown, logged
// and mapped to a sentence. A shape fault is not a finding: no requirement is behind it.
type ShapeFault string

const (
	FaultNotUTF8             ShapeFault = "not_utf8"
	FaultTooLong             ShapeFault = "too_long"
	FaultNotOneLine          ShapeFault = "not_one_line"
	FaultControlCharacter    ShapeFault = "control_character"
	FaultNotAHostName        ShapeFault = "not_a_host_name"
	FaultNotAColour          ShapeFault = "not_a_colour"
	FaultUnknownRole         ShapeFault = "unknown_role"
	FaultNotAnImage          ShapeFault = "not_an_image"
	FaultImageTooLarge       ShapeFault = "image_too_large"
	FaultImageTooWide        ShapeFault = "image_too_wide"
	FaultImageStoredTooLarge ShapeFault = "image_stored_too_large"
	FaultNotAProfile         ShapeFault = "not_a_profile"
	FaultNotAPositionChoice  ShapeFault = "not_a_position_choice"
	FaultNoRationale         ShapeFault = "no_rationale"
	FaultNotAParty           ShapeFault = "not_a_party"
	FaultNoName              ShapeFault = "no_name"
	FaultNotAnAnswer         ShapeFault = "not_an_answer"
	FaultNotADay             ShapeFault = "not_a_day"

	FaultTooManyRows       ShapeFault = "too_many_rows"
	FaultDuplicateRow      ShapeFault = "duplicate_row"
	FaultNotACountry       ShapeFault = "not_a_country"
	FaultNotARegion        ShapeFault = "not_a_region"
	FaultNotALanguage      ShapeFault = "not_a_language"
	FaultNoContact         ShapeFault = "no_contact"
	FaultNotAPhone         ShapeFault = "not_a_phone"
	FaultNotAWebAddress    ShapeFault = "not_a_web_address"
	FaultStatementsMissing ShapeFault = "statements_missing"
	FaultNotAWholeNumber   ShapeFault = "not_a_whole_number"
	FaultOutOfRange        ShapeFault = "out_of_range"
	FaultNotAChoice        ShapeFault = "not_a_choice"
	FaultBadRow            ShapeFault = "bad_row"
)

func (f ShapeFault) Error() string { return "core: value shape: " + string(f) }

// The bounds of the operator's texts. A character is a Unicode code point; a host name is
// counted in octets, as its own rule counts it.
const (
	maxName    = 80
	maxTagline = 160
	maxPurpose = 2000
	maxHost    = 253
	maxLabel   = 63
)

// textShape reads a text in one order and returns its first fault: its encoding, its
// length, its lines, its control characters. No text is trimmed, folded or normalised.
func textShape(text string, max int, lines bool) error {
	if !utf8.ValidString(text) {
		return FaultNotUTF8
	}
	if utf8.RuneCountInString(text) > max {
		return FaultTooLong
	}
	if !lines && strings.Contains(text, "\n") {
		return FaultNotOneLine
	}
	if strings.ContainsFunc(text, func(r rune) bool { return unicode.IsControl(r) && !(lines && r == '\n') }) {
		return FaultControlCharacter
	}
	return nil
}

// NameShape holds a business name to its bound: one line of at most 80 characters.
func NameShape(text string) error { return textShape(text, maxName, false) }

// TaglineShape holds a tagline to its bound: one line of at most 160 characters.
func TaglineShape(text string) error { return textShape(text, maxTagline, false) }

// PurposeShape holds an intended-purpose statement to its bound: at most two thousand
// characters once its trailing whitespace is trimmed, as PurposeText stores it, line feeds
// among them and no other control character anywhere in what was typed, the trimmed end
// included.
func PurposeShape(text string) error {
	if !utf8.ValidString(text) {
		return FaultNotUTF8
	}
	if err := textShape(PurposeText(text), maxPurpose, true); err != nil {
		return err
	}
	if strings.ContainsFunc(text, func(r rune) bool { return unicode.IsControl(r) && r != '\n' }) {
		return FaultControlCharacter
	}
	return nil
}

// HostName holds a domain to a host name's form and returns it lower-cased: at most 253
// octets, two or more labels of ASCII letters, digits and inner hyphens, each of 1 to 63
// octets, the last not all digits. An xn-- label is taken as given.
func HostName(text string) (string, error) {
	if !utf8.ValidString(text) {
		return "", FaultNotUTF8
	}
	if len(text) > maxHost {
		return "", FaultTooLong
	}
	if strings.ContainsFunc(text, unicode.IsControl) {
		return "", FaultControlCharacter
	}
	host := asciiLower(text)
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return "", FaultNotAHostName
	}
	for _, label := range labels {
		if len(label) > maxLabel || !hostLabel(label) {
			return "", FaultNotAHostName
		}
	}
	if allDigits(labels[len(labels)-1]) {
		return "", FaultNotAHostName
	}
	return host, nil
}

// hostLabel reports whether a label is one or more lower-case letters, digits and inner
// hyphens.
func hostLabel(label string) bool {
	if label == "" || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for i := range len(label) {
		if c := label[i]; !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

func allDigits(label string) bool { return strings.Trim(label, "0123456789") == "" }

// asciiLower lower-cases the 26 ASCII letters and nothing else. strings.ToLower would turn
// some letters outside ASCII into ASCII ones, and a look-alike would then pass a form it
// was not typed in.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}
