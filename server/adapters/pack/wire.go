package pack

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The files' shapes on disk. Field order is the canonical order Sign writes.

type manifestWire struct {
	SchemaVersion int        `json:"schema_version"`
	PackVersion   string     `json:"pack_version"`
	Status        string     `json:"status"`
	IssuedAt      string     `json:"issued_at"`
	KeyID         string     `json:"key_id"`
	Files         []fileWire `json:"files"`
}

type fileWire struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type resourcesWire struct {
	Entries []entryWire `json:"entries"`
}

type entryWire struct {
	Country   string         `json:"country"`
	Language  string         `json:"language"`
	AgeBands  []string       `json:"age_bands"`
	Resources []resourceWire `json:"resources"`
}

type resourceWire struct {
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Text       string `json:"text"`
	URL        string `json:"url"`
	Hours      string `json:"hours"`
	VerifiedOn string `json:"verified_on"`
}

type jurisdictionsWire struct {
	Entries []jurisdictionWire `json:"entries"`
}

type jurisdictionWire struct {
	Code       string          `json:"code"`
	Decision   string          `json:"decision"`
	Profiles   []string        `json:"profiles"`
	Conditions string          `json:"conditions"`
	Provisions []provisionWire `json:"provisions"`
}

type provisionWire struct {
	Citation   string `json:"citation"`
	VerifiedOn string `json:"verified_on"`
}

type lexiconWire struct {
	Lists []listWire `json:"lists"`
}

// listWire's operator_option is the one optional field a pack file has: it is written only
// when it is true, so a list without it, and every pack signed before the field existed,
// keeps the bytes it had. An explicit false is read as absent and written back as absent.
type listWire struct {
	ID             string     `json:"id"`
	Rule           string     `json:"rule"`
	OperatorOption bool       `json:"operator_option,omitempty"`
	Terms          []termWire `json:"terms"`
}

type termWire struct {
	Term            string   `json:"term"`
	Profiles        []string `json:"profiles"`
	ClaimPhraseOnly bool     `json:"claim_phrase_only"`
}

type routingWire struct {
	Classifier string     `json:"classifier"`
	Routes     []ruleWire `json:"routes"`
}

type ruleWire struct {
	Route string `json:"route"`
	Model string `json:"model"`
}

type statementsWire struct {
	Statements []statementWire `json:"statements"`
}

type statementWire struct {
	ID        string `json:"id"`
	Locale    string `json:"locale"`
	Revision  int    `json:"revision"`
	Text      string `json:"text"`
	KeyID     string `json:"key_id"`
	Signature string `json:"signature"`
}

// The pack's file names.
const (
	fileJurisdictions = "jurisdictions.json"
	fileLexicon       = "lexicon.json"
	fileResources     = "resources.json"
	fileRouting       = "routing.json"
	fileStatements    = "statements.json"
	fileManifest      = "manifest.json"
	fileSignature     = "manifest.sig"
)

// DataFiles are the five data files' names, in byte order. Callers do not change it.
var DataFiles = []string{fileJurisdictions, fileLexicon, fileResources, fileRouting, fileStatements}

// ManifestFile and SignatureFile are the names of the manifest and its signature.
const (
	ManifestFile  = fileManifest
	SignatureFile = fileSignature
)

// maxDepth bounds how deeply a pack file may nest. The deepest shape a pack file has is
// five levels; the bound keeps a hostile file from exhausting the stack before any
// signature is checked.
const maxDepth = 16

var objectKeyRE = regexp.MustCompile(`^[a-z0-9_]+$`)

// tokenPass walks every token of b: b is valid UTF-8, each object key is lower case, no
// object repeats a key, nothing nests beyond maxDepth, and nothing follows the one value.
// encoding/json allows all of these, even when it disallows unknown fields, and replaces
// an invalid byte without a word, so this pass is the only guard against them.
func tokenPass(b []byte) error {
	if !utf8.Valid(b) {
		return errors.New("not valid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	if err := tokenValue(dec, 0); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("data after the value")
	}
	return nil
}

func tokenValue(dec *json.Decoder, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("nested more than %d deep", maxDepth)
	}
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	d, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch d {
	case '{':
		seen := map[string]bool{}
		for dec.More() {
			kt, err := dec.Token()
			if err != nil {
				return err
			}
			k, _ := kt.(string)
			if !objectKeyRE.MatchString(k) {
				return fmt.Errorf("key %q is not lower case", k)
			}
			if seen[k] {
				return fmt.Errorf("key %q appears twice", k)
			}
			seen[k] = true
			if err := tokenValue(dec, depth+1); err != nil {
				return err
			}
		}
	case '[':
		for dec.More() {
			if err := tokenValue(dec, depth+1); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unexpected %v", d)
	}
	_, err = dec.Token() // the closing delimiter
	return err
}

// laxDecode reads b's first value into v, ignoring fields v does not name.
func laxDecode(b []byte, v any) error {
	return json.NewDecoder(bytes.NewReader(b)).Decode(v)
}

// strictDecode reads b into v, refusing any field v does not name, then refuses any field
// v names that b lacks, and any null. DisallowUnknownFields cannot see a missing field.
func strictDecode(b []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	var generic any
	gen := json.NewDecoder(bytes.NewReader(b))
	gen.UseNumber()
	if err := gen.Decode(&generic); err != nil {
		return err
	}
	return presence(generic, reflect.TypeOf(v).Elem(), "")
}

// presence holds the generic value g to the shape of t: every object has exactly t's
// fields, and nothing is null. A field tagged omitempty may be absent, and no other may.
func presence(g any, t reflect.Type, at string) error {
	if g == nil {
		return fmt.Errorf("%s is null", at)
	}
	switch t.Kind() {
	case reflect.Struct:
		obj, ok := g.(map[string]any)
		if !ok {
			return fmt.Errorf("%s is not an object", at)
		}
		var want []string
		for i := range t.NumField() {
			f := t.Field(i)
			tag := strings.Split(f.Tag.Get("json"), ",")
			name := tag[0]
			want = append(want, name)
			v, ok := obj[name]
			if !ok {
				if slices.Contains(tag[1:], "omitempty") {
					continue
				}
				return fmt.Errorf("%s.%s is missing", at, name)
			}
			if err := presence(v, f.Type, at+"."+name); err != nil {
				return err
			}
		}
		for k := range obj {
			if !slices.Contains(want, k) {
				return fmt.Errorf("%s.%s is not a field", at, k)
			}
		}
	case reflect.Slice:
		arr, ok := g.([]any)
		if !ok {
			return fmt.Errorf("%s is not an array", at)
		}
		for i, v := range arr {
			if err := presence(v, t.Elem(), fmt.Sprintf("%s[%d]", at, i)); err != nil {
				return err
			}
		}
	}
	return nil
}
