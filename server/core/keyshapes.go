package core

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
)

// The shapes a key or a password can be told by.
//
// One table, two readers. The secret scan (cmd/denyscan) reads every tracked file and every
// pushed commit by it; the checked write path reads every text an operator saves, because
// a revision's rows can never be changed and a key saved once could never be taken out. So a
// rule added for the scan is a rule an operator's save meets.

// KeyRule is one key format. There is no entropy rule, so a digest never matches: the
// tree holds thousands of them (go.sum, lockfiles, the lineage and licence records), and
// each is meant to be there.
type KeyRule struct {
	ID string
	re *regexp.Regexp
	// skip, when set, is given the match's submatches and reports a match that is not a
	// secret: an example value, or a throwaway local credential.
	skip func(groups [][]byte) bool
}

// Find returns the start of every match that skip does not excuse.
func (r KeyRule) Find(body []byte) []int {
	var starts []int
	for _, m := range r.re.FindAllSubmatchIndex(body, -1) {
		if r.skip != nil {
			groups := make([][]byte, 0, len(m)/2)
			for i := 0; i+1 < len(m); i += 2 {
				if m[i] < 0 {
					groups = append(groups, nil)
					continue
				}
				groups = append(groups, body[m[i]:m[i+1]])
			}
			if r.skip(groups) {
				continue
			}
		}
		starts = append(starts, m[0])
	}
	return starts
}

// placeholderPassword is an example value written where a password goes.
var placeholderPassword = regexp.MustCompile(`^(?:password|pass|passwd|pw|secret|x+|\*+|\$\{[^}]*\}|\$[a-z_][a-z0-9_]*|<[^>]*>)$`)

// localDatabaseHosts are hosts whose credentials are a throwaway local database's, such
// as CI's service container and a developer's scratch database. A password for one is
// not a hosted database's secret.
var localDatabaseHosts = map[string]bool{"localhost": true, "127.0.0.1": true, "[::1]": true}

func notADatabaseSecret(groups [][]byte) bool {
	password, host := bytes.ToLower(groups[1]), strings.ToLower(string(groups[2]))
	return placeholderPassword.Match(password) || localDatabaseHosts[host]
}

// KeyRules are adapted from gitleaks v8.30.1 and the vendors' own formats, plus a database URL carrying a password. They catch keys with a recognisable
// shape. A key with none is not caught: a legacy 32-hex ElevenLabs or Azure key (it
// cannot be told from an MD5), an AWS secret access key, an SMTP password, an OIDC
// client secret.
var KeyRules = []KeyRule{
	{"anthropic-api-key", regexp.MustCompile(`\bsk-ant-(?:api|admin)\d{2}-[A-Za-z0-9_-]{93}AA`), nil},
	{"openai-api-key", regexp.MustCompile(`\bsk-(?:proj|svcacct|admin)-[A-Za-z0-9_-]{20,}T3BlbkFJ[A-Za-z0-9_-]{20,}|\bsk-(?:proj|svcacct|admin)-[A-Za-z0-9_-]{80,}|\bsk-[A-Za-z0-9]{20}T3BlbkFJ[A-Za-z0-9]{20}`), nil},
	{"aws-access-key-id", regexp.MustCompile(`\b(?:A3T[A-Z0-9]|AKIA|ASIA|ABIA|ACCA)[A-Z2-7]{16}\b`), nil},
	{"github-token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36}\b`), nil},
	{"github-fine-grained-pat", regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{82}\b`), nil},
	{"stripe-secret-key", regexp.MustCompile(`\b(?:sk|rk)_(?:test|live|prod)_[A-Za-z0-9]{20,}`), nil},
	{"stripe-webhook-secret", regexp.MustCompile(`\bwhsec_[A-Za-z0-9]{24,}`), nil},
	{"google-api-key", regexp.MustCompile(`\bAIza[A-Za-z0-9_-]{35}`), nil},
	{"slack-token", regexp.MustCompile(`\bxox[abeoprs]-[A-Za-z0-9-]{10,}`), nil},
	{"huggingface-token", regexp.MustCompile(`\bhf_[A-Za-z]{34}\b`), nil},
	{"modal-token", regexp.MustCompile(`\b(?:ak|as|wk|ws)-[A-Za-z0-9]{20,}\b`), nil},
	{"elevenlabs-api-key", regexp.MustCompile(`\bsk_[a-f0-9]{48}(?:_residency_[a-z0-9]+)?\b`), nil},
	{"private-key", regexp.MustCompile(`-----BEGIN[ A-Z0-9_-]{0,100}PRIVATE KEY(?: BLOCK)?-----`), nil},
	// A connection URL with user:password@, the likeliest leak on a hosted database. A
	// URL with no password does not match; a placeholder password, or a local host, is
	// skipped.
	{"database-url-password",
		regexp.MustCompile(`\b(?:postgres(?:ql)?|mysql|mariadb|rediss?|amqps?|mongodb(?:\+srv)?)://[^:/?#@\s]+:([^@/?#\s]+)@(\[[^\]\s]*\]|[^:/?#\s]+)`),
		notADatabaseSecret},
}

// lineBreak is a line's end and the indentation of the next.
var lineBreak = regexp.MustCompile(`\r?\n[ \t]*`)

// KeyShapes returns the names of the rules that match text, in the table's order, and
// nothing of the text: a caller that shows, logs or stores the result reveals no value.
// The text is read as typed and, when it holds a format character, again with every one
// taken out, as the lexicon reads it (normalise): a key split by a zero-width space or a
// joiner is invisible where it stands and is a key once copied. And when it holds a line
// break, again with each one taken out, together with the spaces that open the next line:
// a key that a page's width wrapped, as a PDF's text comes out, is one line in the file it
// was copied from.
func KeyShapes(text string) []string {
	bodies := [][]byte{[]byte(text)}
	if strings.Contains(text, "\n") {
		bodies = append(bodies, []byte(lineBreak.ReplaceAllString(text, "")))
	}
	if strings.ContainsFunc(text, isFormat) {
		for _, body := range slices.Clone(bodies) {
			bodies = append(bodies, []byte(strings.Map(func(r rune) rune {
				if isFormat(r) {
					return -1
				}
				return r
			}, string(body))))
		}
	}
	var out []string
	for _, r := range KeyRules {
		if slices.ContainsFunc(bodies, func(body []byte) bool { return len(r.Find(body)) > 0 }) {
			out = append(out, r.ID)
		}
	}
	return out
}
