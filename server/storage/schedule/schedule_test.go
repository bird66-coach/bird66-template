package schedule

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// base is a valid schedule of four rows and four tables: Member and Consent key, both
// member-linked, one log row and one operator row, each the home row of one table.
func base() Schedule {
	return Schedule{
		Rows: []Row{
			{Row: "Member", Class: MemberLinked, Fields: []string{"member identifier", "pseudonym key", "created at"}, PermittedBy: "D-11"},
			{Row: "Consent key", Class: MemberLinked, Fields: []string{"consent pseudonym → login identifier", "retention date"}, PermittedBy: "D-2"},
			{Row: "Event log", Class: Pseudonymous, Fields: []string{"pseudonym", "time", "hash chain"}, PermittedBy: "CCR-01"},
			{Row: "Revision", Class: OperatorAndInstance, Fields: []string{"revision identifier", "status"}, PermittedBy: "FR-57"},
		},
		Tables: []Table{
			{Name: "member", Row: "Member", Columns: []Column{
				{Name: "member_id", Type: "text", NotNull: true, Fields: []string{"member identifier"}},
				{Name: "pseudonym", Type: "text", NotNull: true, Fields: []string{"pseudonym key"}},
				{Name: "created_at", Type: "timestamp with time zone", NotNull: true, Fields: []string{"created at"}},
			}},
			{Name: "consent_key", Row: "Consent key", Columns: []Column{
				{Name: "consent_pseudonym", Type: "text", NotNull: true, Fields: []string{"consent pseudonym → login identifier"}},
				{Name: "retention_date", Type: "date", NotNull: true, Fields: []string{"retention date"}},
			}},
			{Name: "event_log", Row: "Event log", Columns: []Column{
				{Name: "chain_seq", Type: "bigint", NotNull: true, Fields: []string{"hash chain"}},
				{Name: "pseudonym", Type: "text", NotNull: false, Fields: []string{"pseudonym"}},
				{Name: "recorded_at", Type: "timestamp with time zone", NotNull: true, Fields: []string{"time"}},
			}},
			{Name: "revision", Row: "Revision", Columns: []Column{
				{Name: "revision_id", Type: "text", NotNull: true, Fields: []string{"revision identifier"}},
				{Name: "status", Type: "text", NotNull: true, Fields: []string{"status"}},
			}},
		},
	}
}

func TestParseIsStrict(t *testing.T) {
	const good = `{"rows":[{"row":"Member","class":"member_linked","fields":["member identifier"],"permitted_by":"D-11"}],` +
		`"tables":[{"name":"member","row":"Member","columns":[{"name":"member_id","type":"text","not_null":true,"fields":["member identifier"]}]}]}`
	if s, err := Parse([]byte(good)); err != nil || len(s.Tables) != 1 || !s.Tables[0].Columns[0].NotNull {
		t.Fatalf("the good file: %+v, %v", s, err)
	}
	const plant = "PLANTVALUE0001"
	cases := map[string]string{
		"unknown key":                `{"rows":[],"tables":[],"surplus":"` + plant + `"}`,
		"trailing data":              good + ` "` + plant + `"`,
		"no not_null":                `{"rows":[],"tables":[{"name":"member","row":"Member","columns":[{"name":"` + plant + `","type":"text","fields":["x"]}]}]}`,
		"string for a list":          `{"rows":[{"row":"Member","class":"member_linked","fields":"` + plant + `","permitted_by":"D-11"}],"tables":[]}`,
		"a repeated key":             `{"rows":[],"tables":[],"tables":[{"name":"` + plant + `","row":"Member","columns":[]}]}`,
		"a repeated key in a column": `{"rows":[],"tables":[{"name":"member","row":"Member","columns":[{"name":"` + plant + `","type":"text","not_null":true,"not_null":false,"fields":["x"]}]}]}`,
		"a case-variant key":         `{"Rows":[],"tables":[{"name":"` + plant + `","row":"Member","columns":[]}]}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(body))
			if !errors.Is(err, ErrMalformed) {
				t.Fatalf("Parse: %v; want ErrMalformed", err)
			}
			if strings.Contains(err.Error(), plant) {
				t.Errorf("the error holds a value from the input: %v", err)
			}
		})
	}
}

func rules(bs []Breach) []string {
	var out []string
	for _, b := range bs {
		out = append(out, b.Rule)
	}
	return out
}

func TestEachRuleFires(t *testing.T) {
	if got := Validate(base()); len(got) != 0 {
		t.Fatalf("the base schedule breaks rules: %+v", got)
	}
	revision := 3
	cases := []struct {
		name, rule string
		plant      func(s *Schedule)
	}{
		{"name: an upper-case column", "name", func(s *Schedule) { s.Tables[revision].Columns[1].Name = "Status" }},
		{"name: a 64-byte name", "name", func(s *Schedule) { s.Tables[revision].Columns[1].Name = "s" + strings.Repeat("x", 63) }},
		{"name: a duplicate column", "name", func(s *Schedule) {
			s.Tables[revision].Columns = append(s.Tables[revision].Columns, s.Tables[revision].Columns[1])
		}},
		{"name: an empty column name", "name", func(s *Schedule) { s.Tables[revision].Columns[1].Name = "" }},
		{"name: whitespace around a row name", "name", func(s *Schedule) { s.Rows[3].Row = "Revision "; s.Tables[revision].Row = "Revision " }},
		{"name: an empty permitted_by", "name", func(s *Schedule) { s.Rows[3].PermittedBy = "" }},
		{"name: an empty phrase", "name", func(s *Schedule) { s.Rows[3].Fields = append(s.Rows[3].Fields, "") }},
		{"fields: a table with no column", "fields", func(s *Schedule) { s.Tables[revision].Columns = nil }},
		{"class: an unknown class", "class", func(s *Schedule) { s.Rows[3].Class = "operator" }},
		{"class: a table whose row is no row", "class", func(s *Schedule) {
			s.Tables = append(s.Tables, Table{Name: "stray", Row: "Nowhere", Columns: []Column{{Name: "a", Type: "text", Fields: []string{"a"}}}})
		}},
		{"fields: a phrase of another row", "fields", func(s *Schedule) { s.Tables[revision].Columns[1].Fields = []string{"retention date"} }},
		{"fields: no field", "fields", func(s *Schedule) { s.Tables[revision].Columns[1].Fields = nil }},
		{"fields: one twice", "fields", func(s *Schedule) { s.Tables[revision].Columns[1].Fields = []string{"status", "status"} }},
		{"type: jsonb", "type", func(s *Schedule) { s.Tables[revision].Columns[1].Type = "jsonb" }},
		{"type: uuid", "type", func(s *Schedule) { s.Tables[revision].Columns[1].Type = "uuid" }},
		{"pseudonym_key: none", "pseudonym_key", func(s *Schedule) { s.Tables[0].Columns[1].Fields = []string{"member identifier"} }},
		{"pseudonym_key: two", "pseudonym_key", func(s *Schedule) {
			s.Tables[0].Columns = append(s.Tables[0].Columns, Column{Name: "second", Type: "text", Fields: []string{"pseudonym key"}})
		}},
		{"consent_mapping: two", "consent_mapping", func(s *Schedule) {
			s.Tables = append(s.Tables, Table{Name: "consent_copy", Row: "Consent key", Columns: []Column{{Name: "retention_date", Type: "date", Fields: []string{"retention date"}}}})
		}},
		{"sealed: text", "sealed", func(s *Schedule) {
			s.Tables[revision].Columns = append(s.Tables[revision].Columns, Column{Name: "x_sealed", Type: "text", Fields: []string{"status"}})
		}},
		{"never: risk_level", "never", func(s *Schedule) {
			s.Tables[revision].Columns = append(s.Tables[revision].Columns, Column{Name: "risk_level", Type: "text", Fields: []string{"status"}})
		}},
		{"rows_used: a row no table names", "rows_used", func(s *Schedule) {
			s.Rows = append(s.Rows, Row{Row: "Keys", Class: OperatorAndInstance, Fields: []string{"key"}, PermittedBy: "D-1"})
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := base()
			c.plant(&s)
			got := Validate(s)
			if len(got) == 0 {
				t.Fatalf("no breach; want %s", c.rule)
			}
			for _, b := range got {
				if b.Rule != c.rule {
					t.Errorf("breaches %v; want only %s", rules(got), c.rule)
					break
				}
			}
		})
	}
}

// TestAnUnknownRowIsHeldToTheStrictestClass: a table whose row the schedule lacks has no
// class of its own, and is read as pseudonymous, where the never list is longest.
func TestAnUnknownRowIsHeldToTheStrictestClass(t *testing.T) {
	s := base()
	s.Tables = append(s.Tables, Table{Name: "orphan", Row: "Nowhere", Columns: []Column{{Name: "token_id", Type: "text", Fields: []string{"x"}}}})
	got := rules(Validate(s))
	if fmt.Sprint(got) != "[class never]" {
		t.Fatalf("breaches %v; want [class never]", got)
	}
}

func TestTheNeverListMatchesTokens(t *testing.T) {
	classes := []Class{MemberLinked, Pseudonymous, OperatorAndInstance}
	everywhere := []string{"dial_position", "interface_state", "referral_flag", "mental_state", "risk_level", "emotion",
		"mood_label", "score", "ip_address", "client_ip", "clientip", "ipaddr", "date_of_birth", "dateofbirth", "dob",
		"birth_year", "tenant_id", "org_id"}
	for _, name := range everywhere {
		for _, class := range classes {
			if item, hit := Never("revision", class, name); !hit || item == "" {
				t.Errorf("%s in a %s table: no match", name, class)
			}
		}
	}
	if item, hit := Never("risk_log", OperatorAndInstance, ""); !hit || item != itemMental {
		t.Errorf("the table risk_log: %q, %v; want %q", item, hit, itemMental)
	}

	byClass := map[string][]Class{
		"member_summary": {MemberLinked, Pseudonymous},
		"member_audio":   {MemberLinked, Pseudonymous},
		"call_recording": {MemberLinked, Pseudonymous},
		"email":          {Pseudonymous},
		"code_hash":      {Pseudonymous},
		"token_id":       {Pseudonymous},
		"otp":            {Pseudonymous},
	}
	for name, in := range byClass {
		for _, class := range classes {
			_, hit := Never("t", class, name)
			if want := hasClass(in, class); hit != want {
				t.Errorf("%s in a %s table: matched %v, want %v", name, class, hit, want)
			}
		}
	}

	nowhere := []string{"course_position", "statement_id", "backup_eligible", "region_agreement", "scope", "recorded_at",
		"membership", "recipient", "zip", "description", "age_band", "filter_rule_id", "classifier_route", "served_country",
		"organ_donor"}
	for _, name := range nowhere {
		for _, class := range classes {
			if item, hit := Never("t", class, name); hit {
				t.Errorf("%s in a %s table matched %q", name, class, item)
			}
		}
	}

	items := map[string]string{
		"dial_position": itemDial, "risk_level": itemMental, "client_ip": itemAddress, "dob": itemBirth,
		"tenant_id": itemTenant, "member_audio": itemAudio, "member_summary": itemSummary, "token_id": itemLogSecret,
	}
	for name, want := range items {
		if item, _ := Never("t", Pseudonymous, name); item != want {
			t.Errorf("%s reports %q; want %q", name, item, want)
		}
	}
}

func TestTheAddressTypes(t *testing.T) {
	for _, name := range []string{"inet", "cidr", "macaddr", "macaddr8"} {
		if !IPType(name) {
			t.Errorf("%s is an address type", name)
		}
	}
	for _, name := range []string{"text", "bytea"} {
		if IPType(name) {
			t.Errorf("%s is not an address type", name)
		}
	}
}

func TestClassOfAndMemberLinkedTables(t *testing.T) {
	s := base()
	if got := s.ClassOf("event_log"); got != Pseudonymous {
		t.Errorf("ClassOf(event_log) = %q", got)
	}
	if got := s.ClassOf("absent"); got != "" {
		t.Errorf("ClassOf(absent) = %q", got)
	}
	got := s.MemberLinkedTables()
	if fmt.Sprint(got) != "[member consent_key]" {
		t.Errorf("MemberLinkedTables = %v", got)
	}
}
