package core

import (
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The one place a model request is built (FR-9; AD-16; CCR-37; Story 5.3). A request is an
// assembled prompt, the settings of the call and the pinned identifier. An email address or
// an IP address in the conversation is taken out here: what goes to the vendor holds
// neither, and the record keeps the words as they were said, since it is not written from
// the request.

// CallSettings is how one call is to be made.
type CallSettings struct {
	MaxTokens int // the bound on the answer, its thinking included
	Effort    Effort
	Thinking  Thinking
}

// Request is the request that sends the prompt to a model. The prompt is not altered. The
// system blocks are the operator's own material and the scaffold's, and go as they are.
func (p Prompt) Request(model string, with CallSettings) ModelRequest {
	said := slices.Clone(p.Conversation)
	for i := range said {
		said[i].Text = withoutAddresses(said[i].Text)
	}
	return ModelRequest{
		Model: model, System: slices.Clone(p.System), Conversation: said,
		MaxTokens: with.MaxTokens, Effort: with.Effort, Thinking: with.Thinking,
	}
}

// What stands in the place of an address.
const (
	emailRemoved = "[email address]"
	ipRemoved    = "[IP address]"
)

var (
	// emailAddress is a run of letters, digits and the marks a mailbox may hold, an @, and a
	// host with a dot in it. A letter may be written with its accent apart.
	emailAddress = regexp.MustCompile("[\\p{L}\\p{M}\\p{Nd}.!#$%&'*+/=?^_`{|}~-]+@" + hostLabelText + `(?:\.` + hostLabelText + `)+`)

	// addressRun is what an IP address is looked for in, and zoneAfter the zone an address
	// of the sixth version can carry behind it.
	addressRun = regexp.MustCompile(`[0-9A-Fa-f.:]+`)
	zoneAfter  = regexp.MustCompile(`^%[0-9A-Za-z._~-]*[0-9A-Za-z]`)
	dottedRun  = regexp.MustCompile(`[0-9]+(?:\.[0-9]+)+`)
)

const hostLabelText = `[\p{L}\p{M}\p{Nd}](?:[\p{L}\p{M}\p{Nd}-]*[\p{L}\p{M}\p{Nd}])?`

// withoutAddresses is a text with every email address and IP address in it replaced. An
// address spoken as words is not recognised.
func withoutAddresses(text string) string {
	return withoutIPs(emailAddress.ReplaceAllLiteralString(text, emailRemoved))
}

func withoutIPs(text string) string {
	var out strings.Builder
	done := 0
	for _, at := range addressRun.FindAllStringIndex(text, -1) {
		if at[0] < done {
			continue // inside a zone that went with the address before it
		}
		from, to := trimmed(text, at[0], at[1])
		run := text[from:to]
		switch {
		case !strings.ContainsAny(run, "0123456789"):
			continue
		case !touched(text, from, to) && isIP(run):
			out.WriteString(text[done:from] + ipRemoved)
			done = to
			if strings.Contains(run, ":") {
				done += len(zoneAfter.FindString(text[to:]))
			}
		default:
			// Not one address whole: a port behind it, or something else run into it.
			out.WriteString(text[done:from])
			out.WriteString(dottedRun.ReplaceAllStringFunc(run, func(group string) string {
				if isIP(group) {
					return ipRemoved
				}
				return group
			}))
			done = to
		}
	}
	return out.String() + text[done:]
}

// trimmed narrows a run to where an address could stand in it: no dot at either end, and no
// colon there but a pair.
func trimmed(text string, from, to int) (int, int) {
	for from < to && text[from] == '.' {
		from++
	}
	for from < to && text[to-1] == '.' {
		to--
	}
	if from < to && text[from] == ':' && !strings.HasPrefix(text[from:to], "::") {
		from++
	}
	if from < to && text[to-1] == ':' && !strings.HasSuffix(text[from:to], "::") {
		to--
	}
	return from, to
}

// touched reports whether a letter or a digit stands against text[from:to].
func touched(text string, from, to int) bool {
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	before, _ := utf8.DecodeLastRuneInString(text[:from])
	after, _ := utf8.DecodeRuneInString(text[to:])
	return word(before) || word(after)
}

func isIP(text string) bool {
	_, err := netip.ParseAddr(text)
	return err == nil
}
