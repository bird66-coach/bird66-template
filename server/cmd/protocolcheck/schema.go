package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The strict reader. It takes the part of JSON Schema draft 2020-12 this repository's
// protocol needs and refuses everything else by name, so a misspelt keyword is an error
// where a general validator would ignore it. Beside the subset it holds the rules every
// message keeps. A refusal names the file, the place and the rule.

// row is one schema the command knows: its name and major, which make its file name; its
// two direction lists, the sender the first names first; the closed list of property names
// it may hold, or nil when the list is open; and the sources written from it.
type row struct {
	name       string
	major      int
	directions [2]string
	properties []string
	outputs    []output
}

func (r row) file() string { return fmt.Sprintf("%s.v%d.json", r.name, r.major) }

// output is one generated source. pkg is the package name, for Go alone.
type output struct {
	path, lang, pkg string
}

// voiceProperties is every property name the voice schema may hold (AD-7). The voice
// service is told no member, pseudonym or session identifier. A new name is refused until
// it is added here, in the commit that adds it to the schema, with its reason.
var voiceProperties = []string{"type", "protocol", "reference_sample", "audio", "utterance", "text", "last", "code"}

// table is every schema in protocol/ and every source written from it. Swift and Kotlin
// join with their clients' rebuild (Epic 10).
var table = []row{
	{
		name: "session", major: 1,
		directions: [2]string{"from_client", "from_instance"},
		outputs: []output{
			{path: "server/transport/sessionv1/frames.go", lang: "go", pkg: "sessionv1"},
			{path: "web/protocol/session_v1.ts", lang: "ts"},
		},
	},
	{
		name: "voice", major: 1,
		directions: [2]string{"from_instance", "from_voice_service"},
		properties: voiceProperties,
		outputs: []output{
			{path: "server/adapters/voice/voicev1/frames.go", lang: "go", pkg: "voicev1"},
			{path: "voice/voice_v1.py", lang: "py"},
		},
	},
}

// schema is one file as the emitters read it. Everything is in the file's order.
type schema struct {
	row         row
	raw         []byte
	description string
	messages    []*message
	directions  [2]direction
}

type direction struct {
	key, description string
	messages         []string
}

type message struct {
	key, description, typ string
	from                  string // the direction list that names it
	fields                []*field
}

type field struct {
	name, description string
	kind              kind
	required          bool
	enum              []string
	audio             *audio
	limits            []limit // a string's minLength and maxLength, an integer's minimum
}

// limit is one bound the schema puts on a field. The sources carry it as a constant, so a
// receiver that holds a frame to it writes no number of its own, and a bound changed in the
// schema alone is a drift the check sees.
type limit struct {
	keyword string // minLength, maxLength or minimum, as the schema writes it
	name    string // the same in snake_case, for the constant's name
	value   int
}

// limitNames are the bounds this command reads, by keyword.
var limitNames = map[string]string{"minLength": "min_length", "maxLength": "max_length", "minimum": "minimum"}

// pythonKeywords are the names Python cannot give a TypedDict's field: a source holding one
// would not load. Go capitalises a field's name and TypeScript quotes a type's, so neither is
// at risk.
var pythonKeywords = []string{"and", "as", "assert", "async", "await", "break", "class", "continue", "def", "del", "elif", "else", "except", "finally", "for", "from", "global", "if", "import", "in", "is", "lambda", "nonlocal", "not", "or", "pass", "raise", "return", "try", "while", "with", "yield"}

type kind int

const (
	kindType kind = iota // the constant type
	kindString
	kindEnum
	kindInteger
	kindBoolean
	kindAudio
)

type audio struct {
	rate, maxSeconds int
}

// maxBytes is the longest the audio may be before it is encoded: 16-bit samples, one channel.
func (a audio) maxBytes() int { return a.rate * a.maxSeconds * 2 }

// base64Length is the length of n bytes in standard base64 with padding.
func base64Length(n int) int { return (n + 2) / 3 * 4 }

// protocolDir is where the schemas are, under the repository's root.
const protocolDir = "protocol"

// load reads every schema the rows name. A file in protocol/ that no row names is refused:
// nothing would hold it to its sources.
func load(root string, rows []row) ([]*schema, error) {
	dir := filepath.Join(root, protocolDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !slices.ContainsFunc(rows, func(r row) bool { return r.file() == e.Name() }) {
			return nil, fmt.Errorf("%s/%s: the command's table does not name this file", protocolDir, e.Name())
		}
	}
	var out []*schema
	for _, r := range rows {
		raw, err := os.ReadFile(filepath.Join(dir, r.file()))
		if err != nil {
			return nil, err
		}
		s, err := parse(r, raw)
		if err != nil {
			return nil, fmt.Errorf("%s/%s: %w", protocolDir, r.file(), err)
		}
		out = append(out, s)
	}
	return out, nil
}

// ---------------------------------------------------------------- the file

const (
	draft     = "https://json-schema.org/draft/2020-12/schema"
	refPrefix = "#/$defs/"
)

// snakeCase wants a letter after each underscore, so no two names become one in camel case.
var snakeCase = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z][a-z0-9]*)*$`)

func parse(r row, raw []byte) (*schema, error) {
	top, err := readJSON(raw)
	if err != nil {
		return nil, err
	}
	if err := top.object("the schema", "$schema", "title", "description", "oneOf", "$defs"); err != nil {
		return nil, err
	}
	s := &schema{row: r, raw: raw}
	if got, err := top.text("the schema", "$schema"); err != nil {
		return nil, err
	} else if got != draft {
		return nil, fmt.Errorf("the schema: $schema is %q, want %q", got, draft)
	}
	if _, err := top.text("the schema", "title"); err != nil {
		return nil, err
	}
	if s.description, err = top.text("the schema", "description"); err != nil {
		return nil, err
	}
	lists, err := top.refs("the schema")
	if err != nil {
		return nil, err
	}
	if !slices.Equal(lists, r.directions[:]) {
		return nil, fmt.Errorf("the schema: oneOf names %q, want the two direction lists %q", lists, r.directions)
	}
	defs, ok := top.get("$defs")
	if !ok || defs.kind != objectNode {
		return nil, errors.New("the schema: $defs must be an object")
	}
	for _, m := range defs.members {
		if !snakeCase.MatchString(m.key) {
			return nil, fmt.Errorf("%s: the name is not snake_case", m.key)
		}
		if i := slices.Index(r.directions[:], m.key); i >= 0 {
			if s.directions[i], err = parseDirection(m); err != nil {
				return nil, err
			}
			continue
		}
		msg, err := parseMessage(m, r.properties)
		if err != nil {
			return nil, err
		}
		s.messages = append(s.messages, msg)
	}
	if err := s.sort(); err != nil {
		return nil, err
	}
	return s, s.distinct()
}

// distinct refuses two types the sources would write under one name: a message, a
// property's enum (error's code is ErrorCode) or a direction. Go and TypeScript would not
// compile, but Python would let the second replace the first.
func (s *schema) distinct() error {
	seen := map[string]string{}
	add := func(name, at string) error {
		if other, ok := seen[name]; ok {
			return fmt.Errorf("%s: the sources would name it %s, as they name %s", at, name, other)
		}
		seen[name] = at
		return nil
	}
	for _, d := range s.directions {
		if err := add(camel(d.key), d.key); err != nil {
			return err
		}
	}
	for _, m := range s.messages {
		if err := add(camel(m.key), m.key); err != nil {
			return err
		}
		for _, f := range m.fields {
			if f.kind == kindEnum {
				if err := add(camel(m.key)+camel(f.name), m.key+"."+f.name); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// sort puts each message in its one direction, and refuses a list or a message that does
// not fit the other.
func (s *schema) sort() error {
	byKey := map[string]*message{}
	for _, m := range s.messages {
		byKey[m.key] = m
	}
	for i, d := range s.directions {
		if len(d.messages) == 0 {
			return fmt.Errorf("%s: the direction list is missing", s.row.directions[i])
		}
		types := map[string]string{}
		for _, key := range d.messages {
			m, ok := byKey[key]
			if !ok {
				return fmt.Errorf("%s: it names %s, which $defs does not hold", d.key, key)
			}
			if m.from != "" {
				return fmt.Errorf("%s: the message is named twice in the direction lists; it goes one way, once", key)
			}
			m.from = d.key
			if other, ok := types[m.typ]; ok {
				return fmt.Errorf("%s: two messages have the type %s: %s and %s", d.key, m.typ, other, key)
			}
			types[m.typ] = key
		}
	}
	for _, m := range s.messages {
		if m.from == "" {
			return fmt.Errorf("%s: the message is in neither direction list", m.key)
		}
	}
	return nil
}

func parseDirection(m member) (direction, error) {
	d := direction{key: m.key}
	err := m.value.object(m.key, "description", "oneOf")
	if err != nil {
		return d, err
	}
	if d.description, err = m.value.text(m.key, "description"); err != nil {
		return d, err
	}
	d.messages, err = m.value.refs(m.key)
	return d, err
}

func parseMessage(m member, closed []string) (*message, error) {
	out := &message{key: m.key}
	n := m.value
	err := n.object(m.key, "description", "type", "properties", "required", "additionalProperties")
	if err != nil {
		return nil, err
	}
	if out.description, err = n.text(m.key, "description"); err != nil {
		return nil, err
	}
	if t, err := n.text(m.key, "type"); err != nil {
		return nil, err
	} else if t != "object" {
		return nil, fmt.Errorf("%s: the message's type is %q, want object", m.key, t)
	}
	if open, ok := n.get("additionalProperties"); !ok || open.kind != boolNode || open.truth {
		return nil, fmt.Errorf("%s: the message is not closed: additionalProperties must be false", m.key)
	}
	properties, ok := n.get("properties")
	if !ok || properties.kind != objectNode || len(properties.members) == 0 {
		return nil, fmt.Errorf("%s: the message has no constant type", m.key)
	}
	for i, p := range properties.members {
		at := m.key + "." + p.key
		if !snakeCase.MatchString(p.key) {
			return nil, fmt.Errorf("%s: the name is not snake_case", at)
		}
		if slices.Contains(pythonKeywords, p.key) {
			return nil, fmt.Errorf("%s: the name is a Python keyword, and the Python source would not load", at)
		}
		if closed != nil && !slices.Contains(closed, p.key) {
			return nil, fmt.Errorf("%s: the name is not on the closed list of what this schema may hold (AD-7)", at)
		}
		f, constant, err := parseField(at, p)
		if err != nil {
			return nil, err
		}
		if (p.key == "type") != (f.kind == kindType) || (i == 0) != (f.kind == kindType) {
			return nil, fmt.Errorf("%s: the message has no constant type as its first property, or has a constant elsewhere", at)
		}
		if f.kind == kindType {
			out.typ = constant
		}
		out.fields = append(out.fields, f)
	}
	required, err := n.strings(m.key, "required")
	if err != nil {
		return nil, err
	}
	for _, name := range required {
		i := slices.IndexFunc(out.fields, func(f *field) bool { return f.name == name })
		if i < 0 {
			return nil, fmt.Errorf("%s: required names %s, which is not a property", m.key, name)
		}
		out.fields[i].required = true
	}
	if !out.fields[0].required {
		return nil, fmt.Errorf("%s: the type is not required", m.key)
	}
	for _, f := range out.fields {
		if !f.required && (f.kind == kindBoolean || f.kind == kindInteger) {
			return nil, fmt.Errorf("%s.%s: an optional boolean or integer is left out of the Go frame when it is false or 0; make it required, or an enum", m.key, f.name)
		}
	}
	return out, nil
}

// parseField reads one property, and returns the constant when it is one.
func parseField(at string, p member) (*field, string, error) {
	f := &field{name: p.key}
	n := p.value
	if err := n.object(at, "description", "const", "type", "enum", "minLength", "maxLength", "minimum", "contentEncoding", "x-audio"); err != nil {
		return nil, "", err
	}
	var err error
	if f.description, err = n.text(at, "description"); err != nil {
		return nil, "", err
	}
	if n.has("const") {
		if err := n.object(at, "description", "const"); err != nil {
			return nil, "", err
		}
		constant, err := n.text(at, "const")
		if err != nil {
			return nil, "", err
		}
		if !snakeCase.MatchString(constant) {
			return nil, "", fmt.Errorf("%s: the type %q is not snake_case", at, constant)
		}
		f.kind = kindType
		return f, constant, nil
	}
	t, err := n.text(at, "type")
	if err != nil {
		return nil, "", err
	}
	switch {
	case t == "integer":
		f.kind = kindInteger
		if err := n.object(at, "description", "type", "minimum"); err != nil {
			return nil, "", err
		}
		if f.limits, err = n.limits(at, "minimum"); err != nil {
			return nil, "", err
		}
	case t == "boolean":
		f.kind = kindBoolean
		if err := n.object(at, "description", "type"); err != nil {
			return nil, "", err
		}
	case t == "string" && n.has("enum"):
		f.kind = kindEnum
		if err := n.object(at, "description", "type", "enum"); err != nil {
			return nil, "", err
		}
		if f.enum, err = n.strings(at, "enum"); err != nil {
			return nil, "", err
		}
		for _, v := range f.enum {
			if !snakeCase.MatchString(v) {
				return nil, "", fmt.Errorf("%s: the value %q is not snake_case", at, v)
			}
		}
	case t == "string" && (n.has("x-audio") || n.has("contentEncoding")):
		f.kind = kindAudio
		if f.audio, err = parseAudio(at, n); err != nil {
			return nil, "", err
		}
	case t == "string":
		f.kind = kindString
		if err := n.object(at, "description", "type", "minLength", "maxLength"); err != nil {
			return nil, "", err
		}
		if f.limits, err = n.limits(at, "minLength", "maxLength"); err != nil {
			return nil, "", err
		}
		if lo, hi := f.limit("minLength"), f.limit("maxLength"); lo != nil && hi != nil && lo.value > hi.value {
			return nil, "", fmt.Errorf("%s: minLength %d is more than maxLength %d", at, lo.value, hi.value)
		}
	default:
		return nil, "", fmt.Errorf("%s: the type %q is not one this command reads", at, t)
	}
	return f, "", nil
}

// limit is the field's bound at keyword, or nil.
func (f *field) limit(keyword string) *limit {
	for i := range f.limits {
		if f.limits[i].keyword == keyword {
			return &f.limits[i]
		}
	}
	return nil
}

// parseAudio reads an audio property. AD-5 fixes the format save the rate: one channel,
// signed 16-bit, little-endian. maxLength is the encoded length of the longest audio, so
// the schema's one checkable limit and its format cannot part.
func parseAudio(at string, n node) (*audio, error) {
	if err := n.object(at, "description", "type", "contentEncoding", "maxLength", "x-audio"); err != nil {
		return nil, err
	}
	if enc, err := n.text(at, "contentEncoding"); err != nil {
		return nil, err
	} else if enc != "base64" {
		return nil, fmt.Errorf("%s: contentEncoding is %q, want base64", at, enc)
	}
	x, ok := n.get("x-audio")
	if !ok {
		return nil, fmt.Errorf("%s: base64 with no x-audio: the bytes are not described", at)
	}
	xa := at + ".x-audio"
	if err := x.object(xa, "sample_rate", "channels", "bits", "byte_order", "max_seconds"); err != nil {
		return nil, err
	}
	numbers := map[string]int{}
	for _, key := range []string{"sample_rate", "channels", "bits", "max_seconds"} {
		v, err := x.integer(xa, key)
		if err != nil {
			return nil, err
		}
		numbers[key] = v
	}
	order, err := x.text(xa, "byte_order")
	if err != nil {
		return nil, err
	}
	if numbers["channels"] != 1 || numbers["bits"] != 16 || order != "little" {
		return nil, fmt.Errorf("%s: the audio is not mono 16-bit little-endian", xa)
	}
	a := &audio{rate: numbers["sample_rate"], maxSeconds: numbers["max_seconds"]}
	if a.rate < 1 || a.maxSeconds < 1 {
		return nil, fmt.Errorf("%s: sample_rate and max_seconds must be at least 1", xa)
	}
	got, err := n.integer(at, "maxLength")
	if err != nil {
		return nil, err
	}
	if want := base64Length(a.maxBytes()); got != want {
		return nil, fmt.Errorf("%s: maxLength is %d, and max_seconds of this audio is %d characters of base64", at, got, want)
	}
	return a, nil
}

// ---------------------------------------------------------------- JSON, in the file's order

type nodeKind int

const (
	objectNode nodeKind = iota
	arrayNode
	stringNode
	numberNode
	boolNode
)

type node struct {
	kind    nodeKind
	members []member
	items   []node
	str     string // a string's text, or a number as written
	truth   bool
}

type member struct {
	key   string
	value node
}

// readJSON reads one JSON value keeping the order of every object's keys, which a Go map
// loses, and refuses a key written twice, which encoding/json lets the last one win.
func readJSON(raw []byte) (node, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	n, err := readNode(dec)
	if errors.Is(err, io.EOF) {
		return node{}, errors.New("the file is empty")
	}
	if err != nil {
		return node{}, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return node{}, errors.New("there is more after the schema's closing brace")
	}
	return n, nil
}

func readNode(dec *json.Decoder) (node, error) {
	tok, err := dec.Token()
	if err != nil {
		return node{}, err
	}
	switch v := tok.(type) {
	case string:
		return node{kind: stringNode, str: v}, nil
	case json.Number:
		return node{kind: numberNode, str: v.String()}, nil
	case bool:
		return node{kind: boolNode, truth: v}, nil
	case json.Delim:
		n := node{kind: arrayNode}
		if v == '{' {
			n.kind = objectNode
		}
		for dec.More() {
			var key string
			if n.kind == objectNode {
				tok, err := dec.Token()
				if err != nil {
					return node{}, err
				}
				key = tok.(string) // the decoder has checked that a key is a string
				if n.has(key) {
					return node{}, fmt.Errorf("the key %q is written twice in one object", key)
				}
			}
			value, err := readNode(dec)
			if err != nil {
				return node{}, err
			}
			if n.kind == objectNode {
				n.members = append(n.members, member{key, value})
			} else {
				n.items = append(n.items, value)
			}
		}
		_, err := dec.Token() // the closing delimiter
		return n, err
	}
	return node{}, errors.New("null has no meaning here")
}

func (n node) get(key string) (node, bool) {
	for _, m := range n.members {
		if m.key == key {
			return m.value, true
		}
	}
	return node{}, false
}

func (n node) has(key string) bool { _, ok := n.get(key); return ok }

// object holds n to an object of the allowed keywords.
func (n node) object(at string, allowed ...string) error {
	if n.kind != objectNode {
		return fmt.Errorf("%s: want an object", at)
	}
	for _, m := range n.members {
		if !slices.Contains(allowed, m.key) {
			return fmt.Errorf("%s: the keyword %q is not one this command reads here", at, m.key)
		}
	}
	return nil
}

// text is the string at key, which must be there and hold more than space.
func (n node) text(at, key string) (string, error) {
	v, ok := n.get(key)
	if !ok || v.kind != stringNode || strings.TrimSpace(v.str) == "" {
		return "", fmt.Errorf("%s: no %s", at, key)
	}
	return v.str, nil
}

func (n node) integer(at, key string) (int, error) {
	v, ok := n.get(key)
	if !ok || v.kind != numberNode {
		return 0, fmt.Errorf("%s: no whole number at %s", at, key)
	}
	i, err := strconv.Atoi(v.str)
	if err != nil {
		return 0, fmt.Errorf("%s: %s is %s, want a whole number", at, key, v.str)
	}
	return i, nil
}

// limits reads the bounds at the keywords given, in the file's order. None may be below 0.
func (n node) limits(at string, keywords ...string) ([]limit, error) {
	var out []limit
	for _, m := range n.members {
		if !slices.Contains(keywords, m.key) {
			continue
		}
		v, err := n.integer(at, m.key)
		if err != nil {
			return nil, err
		}
		if v < 0 {
			return nil, fmt.Errorf("%s: %s is %d, want 0 or more", at, m.key, v)
		}
		out = append(out, limit{keyword: m.key, name: limitNames[m.key], value: v})
	}
	return out, nil
}

// strings is the array of strings at key: at least one, and none twice.
func (n node) strings(at, key string) ([]string, error) {
	v, ok := n.get(key)
	if !ok || v.kind != arrayNode || len(v.items) == 0 {
		return nil, fmt.Errorf("%s: no list at %s", at, key)
	}
	var out []string
	for _, i := range v.items {
		if i.kind != stringNode || slices.Contains(out, i.str) {
			return nil, fmt.Errorf("%s: %s must hold strings, none of them twice", at, key)
		}
		out = append(out, i.str)
	}
	return out, nil
}

// refs is the names a oneOf refers to, each a {"$ref": "#/$defs/name"}.
func (n node) refs(at string) ([]string, error) {
	v, ok := n.get("oneOf")
	if !ok || v.kind != arrayNode || len(v.items) == 0 {
		return nil, fmt.Errorf("%s: no oneOf list", at)
	}
	var out []string
	for _, i := range v.items {
		if err := i.object(at+".oneOf", "$ref"); err != nil {
			return nil, err
		}
		ref, err := i.text(at+".oneOf", "$ref")
		if err != nil {
			return nil, err
		}
		name, ok := strings.CutPrefix(ref, refPrefix)
		if !ok {
			return nil, fmt.Errorf("%s: $ref is %q, want %sname", at, ref, refPrefix)
		}
		out = append(out, name)
	}
	return out, nil
}
