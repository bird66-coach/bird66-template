package schemagate

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"mentor.example/server/storage/schedule"
)

const subject = "instance"

// base is a valid schedule of four rows and four tables, as the schedule package's own
// tests use: Member and Consent key, both member-linked, one log row and one operator row.
func base() schedule.Schedule {
	return schedule.Schedule{
		Rows: []schedule.Row{
			{Row: "Member", Class: schedule.MemberLinked, Fields: []string{"member identifier", "pseudonym key", "created at"}, PermittedBy: "D-11"},
			{Row: "Consent key", Class: schedule.MemberLinked, Fields: []string{"consent pseudonym → login identifier", "retention date"}, PermittedBy: "D-2"},
			{Row: "Event log", Class: schedule.Pseudonymous, Fields: []string{"pseudonym", "time", "hash chain"}, PermittedBy: "CCR-01"},
			{Row: "Revision", Class: schedule.OperatorAndInstance, Fields: []string{"revision identifier", "status"}, PermittedBy: "FR-57"},
		},
		Tables: []schedule.Table{
			{Name: "member", Row: "Member", Columns: []schedule.Column{
				{Name: "member_id", Type: "text", NotNull: true, Fields: []string{"member identifier"}},
				{Name: "pseudonym", Type: "text", NotNull: true, Fields: []string{"pseudonym key"}},
				{Name: "created_at", Type: "timestamp with time zone", NotNull: true, Fields: []string{"created at"}},
			}},
			{Name: "consent_key", Row: "Consent key", Columns: []schedule.Column{
				{Name: "consent_pseudonym", Type: "text", NotNull: true, Fields: []string{"consent pseudonym → login identifier"}},
				{Name: "retention_date", Type: "date", NotNull: true, Fields: []string{"retention date"}},
			}},
			{Name: "event_log", Row: "Event log", Columns: []schedule.Column{
				{Name: "chain_seq", Type: "bigint", NotNull: true, Fields: []string{"hash chain"}},
				{Name: "pseudonym", Type: "text", NotNull: false, Fields: []string{"pseudonym"}},
				{Name: "recorded_at", Type: "timestamp with time zone", NotNull: true, Fields: []string{"time"}},
			}},
			{Name: "revision", Row: "Revision", Columns: []schedule.Column{
				{Name: "revision_id", Type: "text", NotNull: true, Fields: []string{"revision identifier"}},
				{Name: "status", Type: "text", NotNull: true, Fields: []string{"status"}},
			}},
		},
	}
}

// catalogueOf is the catalogue a database exactly as scheduled would give.
func catalogueOf(s schedule.Schedule) Catalogue {
	var c Catalogue
	for _, t := range s.Tables {
		r := Relation{Schema: subject, Name: t.Name, Kind: 'r'}
		for _, col := range t.Columns {
			r.Columns = append(r.Columns, Column{Name: col.Name, Type: col.Type, NotNull: col.NotNull})
		}
		c.Relations = append(c.Relations, r)
	}
	return c
}

func relation(c *Catalogue, name string) *Relation {
	for i := range c.Relations {
		if c.Relations[i].Name == name {
			return &c.Relations[i]
		}
	}
	panic("no relation " + name)
}

// kinds is the set of kinds among ds, sorted.
func kinds(ds []Difference) string {
	set := map[Kind]bool{}
	for _, d := range ds {
		set[d.Kind] = true
	}
	var out []string
	for k := range set {
		out = append(out, string(k))
	}
	sort.Strings(out)
	return "{" + strings.Join(out, " ") + "}"
}

func set(ks ...Kind) string {
	var out []string
	for _, k := range ks {
		out = append(out, string(k))
	}
	sort.Strings(out)
	return "{" + strings.Join(out, " ") + "}"
}

func TestEachKind(t *testing.T) {
	cases := []struct {
		name  string
		plant func(s *schedule.Schedule, c *Catalogue)
		want  string
	}{
		{"a table the catalogue lacks", func(s *schedule.Schedule, c *Catalogue) {
			c.Relations = c.Relations[1:]
		}, set(MissingTable)},
		{"a column the catalogue lacks", func(s *schedule.Schedule, c *Catalogue) {
			r := relation(c, "revision")
			r.Columns = r.Columns[:1]
		}, set(MissingColumn)},
		{"an extra column", func(s *schedule.Schedule, c *Catalogue) {
			r := relation(c, "revision")
			r.Columns = append(r.Columns, Column{Name: "extra", Type: "text"})
		}, set(AddedColumn)},
		{"an extra table", func(s *schedule.Schedule, c *Catalogue) {
			c.Relations = append(c.Relations, Relation{Schema: subject, Name: "extra_table", Kind: 'r', Columns: []Column{{Name: "a", Type: "integer"}}})
		}, set(AddedTable)},
		{"an extra view", func(s *schedule.Schedule, c *Catalogue) {
			c.Relations = append(c.Relations, Relation{Schema: subject, Name: "extra_view", Kind: 'v', Columns: []Column{{Name: "a", Type: "integer"}}})
		}, set(AddedTable)},
		{"a type changed", func(s *schedule.Schedule, c *Catalogue) {
			relation(c, "revision").Columns[1].Type = "character varying(10)"
		}, set(ColumnType)},
		{"nullability changed", func(s *schedule.Schedule, c *Catalogue) {
			relation(c, "revision").Columns[1].NotNull = false
		}, set(Nullability)},
		{"an extra column risk_level", func(s *schedule.Schedule, c *Catalogue) {
			r := relation(c, "revision")
			r.Columns = append(r.Columns, Column{Name: "risk_level", Type: "text"})
		}, set(AddedColumn, NeverScheduled)},
		{"risk_level in both", func(s *schedule.Schedule, c *Catalogue) {
			s.Tables[3].Columns = append(s.Tables[3].Columns, schedule.Column{Name: "risk_level", Type: "text", Fields: []string{"status"}})
			r := relation(c, "revision")
			r.Columns = append(r.Columns, Column{Name: "risk_level", Type: "text"})
		}, set(ScheduleBreach, NeverScheduled)},
		{"token_id in an unscheduled relation", func(s *schedule.Schedule, c *Catalogue) {
			c.Relations = append(c.Relations, Relation{Schema: subject, Name: "extra_table", Kind: 'r', Columns: []Column{{Name: "token_id", Type: "text"}}})
		}, set(AddedTable, NeverScheduled)},
		{"token_id in a scheduled table whose row is unknown", func(s *schedule.Schedule, c *Catalogue) {
			s.Tables = append(s.Tables, schedule.Table{Name: "orphan", Row: "Nowhere", Columns: []schedule.Column{{Name: "token_id", Type: "text", Fields: []string{"x"}}}})
			c.Relations = append(c.Relations, Relation{Schema: subject, Name: "orphan", Kind: 'r', Columns: []Column{{Name: "token_id", Type: "text"}}})
		}, set(ScheduleBreach, NeverScheduled)},
		{"an address type", func(s *schedule.Schedule, c *Catalogue) {
			relation(c, "revision").Columns[1].Address = true
		}, set(AddressType)},
		{"a generated column", func(s *schedule.Schedule, c *Catalogue) {
			relation(c, "revision").Columns[1].Generated = true
		}, set(Stray)},
		{"an identity column", func(s *schedule.Schedule, c *Catalogue) {
			relation(c, "revision").Columns[0].Identity = true
		}, set(Stray)},
		{"a view where a table is scheduled", func(s *schedule.Schedule, c *Catalogue) {
			relation(c, "revision").Kind = 'v'
		}, set(Stray)},
		{"a materialised view where a table is scheduled", func(s *schedule.Schedule, c *Catalogue) {
			relation(c, "revision").Kind = 'm'
		}, set(Stray)},
		{"a stray line", func(s *schedule.Schedule, c *Catalogue) {
			c.Strays = append(c.Strays, "sequence instance.s")
		}, set(Stray)},
		{"an ownership line", func(s *schedule.Schedule, c *Catalogue) {
			c.NotOwned = append(c.NotOwned, "relation x owned by y")
		}, set(NotOwned)},
		{"the clean pair", func(s *schedule.Schedule, c *Catalogue) {}, set()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := base()
			c := catalogueOf(s)
			tc.plant(&s, &c)
			got := Compare(s, c, subject)
			if kinds(got) != tc.want {
				t.Errorf("kinds %s; want %s: %+v", kinds(got), tc.want, got)
			}
		})
	}
}

func TestTheOrderIsFixed(t *testing.T) {
	s := base()
	c := catalogueOf(s)
	c.Relations = c.Relations[1:] // member is missing
	r := relation(&c, "revision")
	r.Columns = append(r.Columns[:1], Column{Name: "extra", Type: "text"}) // status missing, extra added
	c.Relations = append(c.Relations, Relation{Schema: subject, Name: "extra_table", Kind: 'r'})
	want := []Kind{MissingTable, MissingColumn, AddedColumn, AddedTable}
	for i := 0; i < 2; i++ {
		var got []Kind
		for _, d := range Compare(s, c, subject) {
			got = append(got, d.Kind)
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("run %d: %v; want %v", i, got, want)
		}
	}
}
