// Package schedule reads and checks the machine-readable copy of Appendix C: the schedule
// of every field the database may hold (AD-8). It runs no SQL. The schema gate holds the
// database to the schedule; this package holds the schedule to its own rules, so that the
// schedule cannot name what Appendix C never schedules.
//
// The file has two lists. "rows" is Appendix C's rows in its order, each with its class, its
// field phrases verbatim and its "Permitted by" cell. "tables" is every table the chain
// creates; each names its home row, and each of its columns names one or more of that
// row's phrases. A column can name only its own home row's phrases, which is what makes
// every column map to exactly one row (AD-8).
package schedule

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// Class is one of the three classes of table (AD-9), as Appendix C's three headings.
type Class string

const (
	MemberLinked        Class = "member_linked"
	Pseudonymous        Class = "pseudonymous_append_only"
	OperatorAndInstance Class = "operator_and_instance"
)

// Row is one row of Appendix C.
type Row struct {
	Row, PermittedBy string
	Class            Class
	Fields           []string
}

// Column is one scheduled column. Type is format_type's rendering with only pg_catalog on
// the search path.
type Column struct {
	Name, Type string
	NotNull    bool
	Fields     []string
}

// Table is one scheduled table and the Appendix C row it belongs to.
type Table struct {
	Name, Row string
	Columns   []Column
}

// Schedule is the whole file.
type Schedule struct {
	Rows   []Row
	Tables []Table
}

// ErrMalformed is returned for a file that is not a schedule.
var ErrMalformed = errors.New("schedule: the file is not a schedule")

type rawRow struct {
	Row         *string   `json:"row"`
	Class       *string   `json:"class"`
	Fields      *[]string `json:"fields"`
	PermittedBy *string   `json:"permitted_by"`
}

type rawColumn struct {
	Name    *string   `json:"name"`
	Type    *string   `json:"type"`
	NotNull *bool     `json:"not_null"`
	Fields  *[]string `json:"fields"`
}

type rawTable struct {
	Name    *string      `json:"name"`
	Row     *string      `json:"row"`
	Columns *[]rawColumn `json:"columns"`
}

type rawSchedule struct {
	Rows   *[]rawRow   `json:"rows"`
	Tables *[]rawTable `json:"tables"`
}

// unknownField is the decoder's wording for a key the struct lacks.
var unknownField = regexp.MustCompile(`^json: unknown field "([^"]*)"$`)

// knownKeys are the file's keys, exactly as spelt.
var knownKeys = map[string]bool{
	"rows": true, "tables": true, "row": true, "class": true, "fields": true, "permitted_by": true,
	"name": true, "type": true, "not_null": true, "columns": true,
}

// checkKeys walks the file's tokens and refuses a key that is not exactly a known key, or
// a key repeated in one object: the decoder would match a key case-insensitively and keep
// the last of two, so what a reader sees is not always what applies.
func checkKeys(b []byte) error {
	type frame struct {
		object    bool
		expectKey bool
		keys      map[string]bool
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	var stack []*frame
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return decodeError(err)
		}
		var top *frame
		if len(stack) > 0 {
			top = stack[len(stack)-1]
		}
		switch v := tok.(type) {
		case json.Delim:
			switch v {
			case '{':
				stack = append(stack, &frame{object: true, expectKey: true, keys: map[string]bool{}})
				continue
			case '[':
				stack = append(stack, &frame{})
				continue
			default:
				stack = stack[:len(stack)-1]
			}
		case string:
			if top != nil && top.object && top.expectKey {
				if !knownKeys[v] {
					return fmt.Errorf("%w: unknown key %s", ErrMalformed, v)
				}
				if top.keys[v] {
					return fmt.Errorf("%w: the key %s is repeated", ErrMalformed, v)
				}
				top.keys[v] = true
				top.expectKey = false
				continue
			}
		}
		// A value has ended; the parent, if an object, expects a key next.
		if len(stack) > 0 {
			if parent := stack[len(stack)-1]; parent.object {
				parent.expectKey = true
			}
		}
	}
}

// Parse decodes the file strictly. It returns ErrMalformed for an unknown key, a repeated
// key, trailing data, a missing key, or a wrong type. It does not validate. An error names
// the key or the offset, never a value from the file.
func Parse(b []byte) (Schedule, error) {
	if err := checkKeys(b); err != nil {
		return Schedule{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var raw rawSchedule
	if err := dec.Decode(&raw); err != nil {
		return Schedule{}, decodeError(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Schedule{}, fmt.Errorf("%w: trailing data after offset %d", ErrMalformed, dec.InputOffset())
	}
	missing := func(key string) error {
		return fmt.Errorf("%w: a required key is missing: %s", ErrMalformed, key)
	}
	if raw.Rows == nil {
		return Schedule{}, missing("rows")
	}
	if raw.Tables == nil {
		return Schedule{}, missing("tables")
	}
	var s Schedule
	for i, r := range *raw.Rows {
		switch {
		case r.Row == nil:
			return Schedule{}, missing(fmt.Sprintf("rows[%d].row", i))
		case r.Class == nil:
			return Schedule{}, missing(fmt.Sprintf("rows[%d].class", i))
		case r.Fields == nil:
			return Schedule{}, missing(fmt.Sprintf("rows[%d].fields", i))
		case r.PermittedBy == nil:
			return Schedule{}, missing(fmt.Sprintf("rows[%d].permitted_by", i))
		}
		s.Rows = append(s.Rows, Row{Row: *r.Row, Class: Class(*r.Class), Fields: *r.Fields, PermittedBy: *r.PermittedBy})
	}
	for i, t := range *raw.Tables {
		switch {
		case t.Name == nil:
			return Schedule{}, missing(fmt.Sprintf("tables[%d].name", i))
		case t.Row == nil:
			return Schedule{}, missing(fmt.Sprintf("tables[%d].row", i))
		case t.Columns == nil:
			return Schedule{}, missing(fmt.Sprintf("tables[%d].columns", i))
		}
		table := Table{Name: *t.Name, Row: *t.Row}
		for j, c := range *t.Columns {
			at := fmt.Sprintf("tables[%d].columns[%d]", i, j)
			switch {
			case c.Name == nil:
				return Schedule{}, missing(at + ".name")
			case c.Type == nil:
				return Schedule{}, missing(at + ".type")
			case c.NotNull == nil:
				return Schedule{}, missing(at + ".not_null")
			case c.Fields == nil:
				return Schedule{}, missing(at + ".fields")
			}
			table.Columns = append(table.Columns, Column{Name: *c.Name, Type: *c.Type, NotNull: *c.NotNull, Fields: *c.Fields})
		}
		s.Tables = append(s.Tables, table)
	}
	return s, nil
}

// decodeError rewrites the decoder's error so that it names a key or an offset only.
func decodeError(err error) error {
	var syntax *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax):
		return fmt.Errorf("%w: not JSON at offset %d", ErrMalformed, syntax.Offset)
	case errors.As(err, &typ):
		return fmt.Errorf("%w: the key %s has the wrong type, at offset %d", ErrMalformed, typ.Field, typ.Offset)
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return fmt.Errorf("%w: the file ends early", ErrMalformed)
	}
	if m := unknownField.FindStringSubmatch(err.Error()); m != nil {
		return fmt.Errorf("%w: unknown key %s", ErrMalformed, m[1])
	}
	return fmt.Errorf("%w: undecodable", ErrMalformed)
}

// Breach is one rule a schedule breaks.
type Breach struct {
	Rule          string // a fixed word: name, class, fields, type, pseudonym_key, consent_mapping, sealed, never, rows_used
	Table, Column string
	Detail        string
}

// identifier is a name Postgres keeps as written, unquoted.
var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// types are the seven types a scheduled column may have.
var types = map[string]bool{
	"text": true, "bytea": true, "boolean": true, "bigint": true, "date": true,
	"timestamp with time zone": true, "text[]": true,
}

// freeForm are the types that hold any shape of data; they are refused by name.
var freeForm = map[string]bool{"json": true, "jsonb": true, "xml": true, "hstore": true}

const (
	pseudonymPhrase = "pseudonym key"
	memberRow       = "Member"
	consentKeyRow   = "Consent key"
)

// Validate checks the schedule against every rule and returns every breach, in a fixed
// order: rows, then each table and its columns, then the rules over the whole schedule.
func Validate(s Schedule) []Breach {
	var out []Breach
	add := func(rule, table, column, detail string) {
		out = append(out, Breach{Rule: rule, Table: table, Column: column, Detail: detail})
	}

	rows := map[string]Row{}
	for _, r := range s.Rows {
		if r.Row == "" {
			add("name", "", "", "a row has no name")
			continue
		}
		if strings.TrimSpace(r.Row) != r.Row {
			add("name", "", "", "the row "+r.Row+" has whitespace around its name")
		}
		if _, dup := rows[r.Row]; dup {
			add("name", "", "", "two rows are named "+r.Row)
			continue
		}
		rows[r.Row] = r
		if r.PermittedBy == "" {
			add("name", "", "", "the row "+r.Row+" has no permitted_by")
		}
		for _, f := range r.Fields {
			if f == "" {
				add("name", "", "", "the row "+r.Row+" has an empty phrase")
			}
		}
		switch r.Class {
		case MemberLinked, Pseudonymous, OperatorAndInstance:
		default:
			add("class", "", "", "the row "+r.Row+" has no known class")
		}
	}

	tables := map[string]bool{}
	used := map[string]bool{}
	pseudonymKeys, consentTables := 0, 0
	for _, t := range s.Tables {
		checkName(add, t.Name, "", t.Name, tables)
		home, known := rows[t.Row]
		// A table whose row the schedule lacks is held to the strictest class.
		class := Pseudonymous
		if !known {
			add("class", t.Name, "", "the table's row is no row of the schedule")
		} else {
			class = home.Class
			used[t.Row] = true
			if t.Row == consentKeyRow {
				consentTables++
			}
		}
		if item, hit := Never(t.Name, class, ""); hit {
			add("never", t.Name, "", item)
		}
		if len(t.Columns) == 0 {
			add("fields", t.Name, "", "the table has no column")
		}
		columns := map[string]bool{}
		for _, c := range t.Columns {
			checkName(add, t.Name, c.Name, c.Name, columns)
			if known {
				checkFields(add, t.Name, c, home)
			}
			for _, f := range c.Fields {
				if f == pseudonymPhrase && t.Row == memberRow {
					pseudonymKeys++
				}
			}
			switch {
			case freeForm[c.Type]:
				add("type", t.Name, c.Name, "a free-form type is never scheduled: "+c.Type)
			case !types[c.Type]:
				add("type", t.Name, c.Name, "not a scheduled type: "+c.Type)
			}
			if strings.HasSuffix(c.Name, "_sealed") && c.Type != "bytea" {
				add("sealed", t.Name, c.Name, "a sealed column is bytea")
			}
			if item, hit := Never(t.Name, class, c.Name); c.Name != "" && hit {
				add("never", t.Name, c.Name, item)
			}
		}
	}

	if pseudonymKeys != 1 {
		add("pseudonym_key", "", "", fmt.Sprintf("%d columns name the Member row's pseudonym key; exactly one may", pseudonymKeys))
	}
	if consentTables != 1 {
		add("consent_mapping", "", "", fmt.Sprintf("%d tables have Consent key as their row; exactly one may", consentTables))
	}
	for _, r := range s.Rows {
		if r.Row != "" && !used[r.Row] {
			add("rows_used", "", "", "no table has the row "+r.Row)
			used[r.Row] = true
		}
	}
	return out
}

// checkName holds one table or column name to the identifier rules and to uniqueness
// within seen. The name is given on its own, so an empty column name is checked as itself.
func checkName(add func(rule, table, column, detail string), table, column, name string, seen map[string]bool) {
	switch {
	case !identifier.MatchString(name):
		add("name", table, column, "not a lower-case identifier")
	case len(name) > 63:
		add("name", table, column, "longer than 63 bytes")
	}
	if seen[name] {
		add("name", table, column, "the name is used twice")
	}
	seen[name] = true
}

// checkFields holds a column to its home row: at least one field, each a phrase of that
// row, none twice.
func checkFields(add func(rule, table, column, detail string), table string, c Column, home Row) {
	if len(c.Fields) == 0 {
		add("fields", table, c.Name, "the column names no field")
		return
	}
	phrases := map[string]bool{}
	for _, f := range home.Fields {
		phrases[f] = true
	}
	named := map[string]bool{}
	for _, f := range c.Fields {
		if !phrases[f] {
			add("fields", table, c.Name, "a field that is no phrase of the row "+home.Row)
		}
		if named[f] {
			add("fields", table, c.Name, "a field named twice")
		}
		named[f] = true
	}
}

// The never-scheduled items, as Appendix C writes them, and the single-tenant rule.
const (
	itemDial      = "a safety-dial position, interface state, or medical-referral flag against a member (D-4)"
	itemMental    = "a mental state, risk level, emotion, or score of the member (CCR-28, CCR-33)"
	itemSummary   = "a summary not confirmed by the member as theirs (CCR-35)"
	itemAudio     = "member audio (FR-15)"
	itemAddress   = "an IP address"
	itemBirth     = "a date of birth after the age check (D-10)"
	itemLogSecret = "an email address, IP address, code or token in any log table"
	itemTenant    = "a tenant key (NFR-7)"
)

// entry is one never-scheduled name: a run of tokens, the item it stands for, and the
// classes it applies in (nil: every class).
type entry struct {
	tokens  []string
	item    string
	classes []Class
}

func words(item string, classes []Class, ws ...string) []entry {
	out := make([]entry, 0, len(ws))
	for _, w := range ws {
		out = append(out, entry{tokens: strings.Fields(w), item: item, classes: classes})
	}
	return out
}

// never is the never-scheduled list. A name is matched by token, never by substring: a
// substring rule would fire on "membership" and "recipient" for "ip".
var never = func() []entry {
	memberOrLog := []Class{MemberLinked, Pseudonymous}
	logOnly := []Class{Pseudonymous}
	var out []entry
	out = append(out, words(itemDial, nil, "dial", "interface state", "referral")...)
	out = append(out, words(itemMental, nil, "mental", "risk",
		"emotion", "emotions", "emotional", "mood", "sentiment", "affect", "feeling", "feelings",
		"score", "scores", "scoring")...)
	out = append(out, words(itemAddress, nil, "ip", "ipaddr", "ipaddress", "clientip", "inet")...)
	out = append(out, words(itemBirth, nil, "birth", "birthdate", "birthday", "birthyear", "dob", "dateofbirth")...)
	out = append(out, words(itemTenant, nil, "tenant", "tenants", "tenancy", "org", "orgs", "organisation", "organization")...)
	out = append(out, words(itemSummary, memberOrLog, "summary", "summaries")...)
	out = append(out, words(itemAudio, memberOrLog, "audio", "recording", "recordings")...)
	out = append(out, words(itemLogSecret, logOnly, "email", "code", "codes", "token", "tokens", "otp")...)
	return out
}()

// separator is any character that splits a name into tokens.
var separator = regexp.MustCompile(`[^a-z0-9]+`)

func tokens(name string) []string {
	var out []string
	for _, t := range separator.Split(strings.ToLower(name), -1) {
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

// Never reports the never-scheduled item a name matches. An empty column means the table
// name is checked. The class decides the class-bound entries.
func Never(table string, class Class, column string) (item string, matched bool) {
	name := column
	if column == "" {
		name = table
	}
	toks := tokens(name)
	for _, e := range never {
		if e.classes != nil && !hasClass(e.classes, class) {
			continue
		}
		if containsRun(toks, e.tokens) {
			return e.item, true
		}
	}
	return "", false
}

func hasClass(classes []Class, c Class) bool {
	for _, x := range classes {
		if x == c {
			return true
		}
	}
	return false
}

func containsRun(toks, run []string) bool {
	for i := 0; i+len(run) <= len(toks); i++ {
		match := true
		for j := range run {
			if toks[i+j] != run[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// IPType reports whether a type name is one of the address types.
func IPType(name string) bool {
	switch name {
	case "inet", "cidr", "macaddr", "macaddr8":
		return true
	}
	return false
}

// ClassOf is a table's class, from its home row; "" for a table the schedule lacks.
func (s Schedule) ClassOf(table string) Class {
	for _, t := range s.Tables {
		if t.Name == table {
			for _, r := range s.Rows {
				if r.Row == t.Row {
					return r.Class
				}
			}
			return ""
		}
	}
	return ""
}

// MemberLinkedTables is the names of the member-linked tables, in schedule order.
func (s Schedule) MemberLinkedTables() []string {
	var out []string
	for _, t := range s.Tables {
		if s.ClassOf(t.Name) == MemberLinked {
			out = append(out, t.Name)
		}
	}
	return out
}
