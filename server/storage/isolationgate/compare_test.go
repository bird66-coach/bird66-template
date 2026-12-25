package isolationgate

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"mentor.example/server/storage/lifetime"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/schedule"
	"mentor.example/server/storage/schema"
)

const testPrefix = "t1_1_"

func realSchedule(t *testing.T) schedule.Schedule {
	t.Helper()
	s, err := schedule.Parse(schema.ScheduleFile())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return s
}

// cleanCatalogue is a catalogue that holds exactly what want expects, built without a
// database.
func cleanCatalogue(t *testing.T, want Matrix) Catalogue {
	t.Helper()
	sched := realSchedule(t)
	c := Catalogue{Privileges: map[Grant]bool{}, Attributes: map[string]Attributes{}, Settings: map[string][]string{}}
	for g := range want.Privileges {
		c.Privileges[g] = true
		c.ACL = append(c.ACL, ACLEntry{Object: g.Object, Grantor: want.Owner, Grantee: g.Grantee, Privilege: g.Privilege})
	}
	for r, a := range want.Attributes {
		c.Attributes[r] = a
	}
	for r, s := range want.Settings {
		c.Settings[r] = append([]string(nil), s...)
	}
	for log, key := range lifetime.ChainKeys {
		c.Triggers = append(c.Triggers,
			TriggerRow{Table: log, Name: "chain", Function: "log_chain", Enabled: "A", Type: 7, Args: []string{strconv.FormatInt(key, 10)}, OwnFunction: true},
			TriggerRow{Table: log, Name: "refuse_row", Function: "log_refuse", Enabled: "A", Type: 27, OwnFunction: true},
			TriggerRow{Table: log, Name: "refuse_statement", Function: "log_refuse", Enabled: "A", Type: 58, OwnFunction: true},
		)
	}
	c.Triggers = append(c.Triggers,
		TriggerRow{Table: "revision", Name: "guard", Function: "revision_guard", Enabled: "A", Type: 23, OwnFunction: true},
		TriggerRow{Table: "revision", Name: "refuse_row", Function: "log_refuse", Enabled: "A", Type: 11, OwnFunction: true},
		TriggerRow{Table: "revision", Name: "refuse_statement", Function: "log_refuse", Enabled: "A", Type: 34, OwnFunction: true},
	)
	c.Triggers = append(c.Triggers,
		TriggerRow{Table: "sealed_key", Name: "guard", Function: "sealed_key_guard", Enabled: "A", Type: 19, OwnFunction: true})
	for _, table := range []string{"content_file", "configuration_file", "processor_terms_file", "overlay_file"} {
		c.Triggers = append(c.Triggers,
			TriggerRow{Table: table, Name: "refuse_row", Function: "log_refuse", Enabled: "A", Type: 27, OwnFunction: true},
			TriggerRow{Table: table, Name: "refuse_statement", Function: "log_refuse", Enabled: "A", Type: 58, OwnFunction: true},
		)
	}
	for name, f := range functions {
		var cfg []string
		if f.definer {
			cfg = append(cfg, "search_path="+want.Schema+", pg_temp")
		}
		if f.utc {
			cfg = append(cfg, "TimeZone=UTC")
		}
		if f.bounded {
			cfg = append(cfg, lockTimeout)
		}
		c.Functions = append(c.Functions, FunctionRow{Name: name, Arguments: f.arguments, Result: f.result, Kind: "f",
			Owner: want.Owner, Definer: f.definer, Config: cfg})
	}
	for _, log := range logsOf(sched) {
		for _, tbl := range sched.Tables {
			if tbl.Name != log {
				continue
			}
			for _, col := range tbl.Columns {
				if col.Type != "text" {
					c.LogColumns = append(c.LogColumns, LogColumn{Table: log, Column: col.Name, Type: col.Type})
					continue
				}
				pattern := map[columnClass]string{hashColumn: hashPattern, identifierColumn: identifierPattern, tokenColumn: tokenPattern}[columnClasses[col.Name]]
				c.LogColumns = append(c.LogColumns, LogColumn{Table: log, Column: col.Name, Type: "text",
					Checks: []Check{{Definition: patternBound(col.Name, pattern), Validated: true}}})
			}
		}
	}
	return c
}

func expected(t *testing.T) Matrix {
	t.Helper()
	return Expected(testPrefix, "instance", realSchedule(t))
}

// only reports whether every finding is of kind k, and there is at least one.
func only(fs []Finding, k Kind) bool {
	for _, f := range fs {
		if f.Kind != k {
			return false
		}
	}
	return len(fs) > 0
}

func TestACleanCatalogueReadsClean(t *testing.T) {
	want := expected(t)
	if got := Compare(cleanCatalogue(t, want), want); len(got) != 0 {
		t.Errorf("findings on a clean catalogue: %v", got)
	}
}

// onTrigger changes one trigger of the catalogue, and dropTrigger removes one.
func onTrigger(table, name string, change func(*TriggerRow)) func(*Catalogue, Matrix) {
	return func(c *Catalogue, _ Matrix) {
		for i := range c.Triggers {
			if c.Triggers[i].Table == table && c.Triggers[i].Name == name {
				change(&c.Triggers[i])
			}
		}
	}
}

func dropTrigger(table, name string) func(*Catalogue, Matrix) {
	return func(c *Catalogue, _ Matrix) {
		c.Triggers = slices.DeleteFunc(c.Triggers, func(tr TriggerRow) bool { return tr.Table == table && tr.Name == name })
	}
}

func TestCompareReportsEachKind(t *testing.T) {
	conv, export := roles.Name(testPrefix, roles.Conversation), roles.Name(testPrefix, roles.Export)
	for _, c := range []struct {
		name   string
		change func(c *Catalogue, want Matrix)
		kind   Kind
		object string
	}{
		{"a privilege held and not expected", func(c *Catalogue, _ Matrix) {
			c.Privileges[Grant{conv, "table", "safety_log", "SELECT"}] = true
		}, Privilege, "table safety_log"},
		{"a privilege expected and not held", func(c *Catalogue, _ Matrix) {
			delete(c.Privileges, Grant{export, "table", "safety_log", "SELECT"})
		}, Privilege, "table safety_log"},
		{"a grant option held", func(c *Catalogue, _ Matrix) {
			c.Privileges[Grant{export, "table", "event_log", "SELECT WITH GRANT OPTION"}] = true
		}, Privilege, "table event_log"},
		{"a grantee outside the six", func(c *Catalogue, want Matrix) {
			c.ACL = append(c.ACL, ACLEntry{Object: "event_log", Grantor: want.Owner, Grantee: "someone", Privilege: "SELECT"})
		}, Grantee, "event_log"},
		{"a grant passed on", func(c *Catalogue, _ Matrix) {
			c.ACL = append(c.ACL, ACLEntry{Object: "event_log", Grantor: export, Grantee: conv, Privilege: "SELECT"})
		}, Grantee, "event_log"},
		{"a grantable entry", func(c *Catalogue, want Matrix) {
			c.ACL = append(c.ACL, ACLEntry{Object: "event_log", Grantor: want.Owner, Grantee: export, Privilege: "SELECT", Grantable: true})
		}, Grantee, "event_log"},
		{"a membership", func(c *Catalogue, _ Matrix) {
			c.Memberships = append(c.Memberships, conv+" is a member of "+export)
		}, Membership, ""},
		{"a default privilege", func(c *Catalogue, want Matrix) {
			c.Defaults = append(c.Defaults, want.Owner+" * r")
		}, DefaultPrivilege, ""},
		{"a role attribute", func(c *Catalogue, _ Matrix) {
			a := c.Attributes[conv]
			a.CreateDB = true
			c.Attributes[conv] = a
		}, RoleAttribute, ""},
		{"an extra role setting", func(c *Catalogue, _ Matrix) {
			c.Settings[conv] = append(c.Settings[conv], "this statement_timeout=0")
		}, RoleSetting, ""},
		{"a trigger enabled on origin only", func(c *Catalogue, _ Matrix) {
			for i := range c.Triggers {
				if c.Triggers[i].Table == "event_log" && c.Triggers[i].Name == "refuse_row" {
					c.Triggers[i].Enabled = "O"
				}
			}
		}, Trigger, "event_log.refuse_row"},
		{"a function outside the chain", func(c *Catalogue, want Matrix) {
			c.Functions = append(c.Functions, FunctionRow{Name: "gate_read", Arguments: "", Result: "SETOF safety_log", Kind: "f", Owner: want.Owner, Definer: true})
		}, Function, "gate_read"},
		{"a loosened bound", func(c *Catalogue, _ Matrix) {
			for i := range c.LogColumns {
				if c.LogColumns[i].Table == "event_log" && c.LogColumns[i].Column == "version" {
					c.LogColumns[i].Checks = []Check{{Definition: "CHECK ((length(version) < 100000))", Validated: true}}
				}
			}
		}, FreeText, "event_log.version"},
		{"a log text column of no known class", func(c *Catalogue, _ Matrix) {
			c.LogColumns = append(c.LogColumns, LogColumn{Table: "safety_log", Column: "gate_note", Type: "text",
				Checks: []Check{{Definition: patternBound("gate_note", tokenPattern), Validated: true}}})
		}, FreeText, "safety_log.gate_note"},
		{"a log column of a type no bound holds", func(c *Catalogue, _ Matrix) {
			c.LogColumns = append(c.LogColumns, LogColumn{Table: "safety_log", Column: "gate_notes", Type: "text[]"})
		}, FreeText, "safety_log.gate_notes"},
		{"a setting made for every role", func(c *Catalogue, _ Matrix) {
			c.Settings[EveryRole] = []string{"this default_transaction_isolation=serializable"}
		}, RoleSetting, ""},
		{"a trigger with a WHEN clause", func(c *Catalogue, _ Matrix) {
			for i := range c.Triggers {
				if c.Triggers[i].Table == "event_log" && c.Triggers[i].Name == "refuse_row" {
					c.Triggers[i].When = true
				}
			}
		}, Trigger, "event_log.refuse_row"},
		{"a trigger for an UPDATE of one column", func(c *Catalogue, _ Matrix) {
			for i := range c.Triggers {
				if c.Triggers[i].Table == "event_log" && c.Triggers[i].Name == "refuse_statement" {
					c.Triggers[i].Columns = "1"
				}
			}
		}, Trigger, "event_log.refuse_statement"},
		{"a trigger calling a namesake outside the schema", func(c *Catalogue, _ Matrix) {
			for i := range c.Triggers {
				if c.Triggers[i].Table == "event_log" && c.Triggers[i].Name == "refuse_row" {
					c.Triggers[i].OwnFunction = false
				}
			}
		}, Trigger, "event_log.refuse_row"},
		{"the chain trigger's lock wait unbounded", func(c *Catalogue, _ Matrix) {
			for i := range c.Functions {
				if c.Functions[i].Name == "log_chain" {
					c.Functions[i].Config = []string{"search_path=instance, pg_temp", "TimeZone=UTC"}
				}
			}
		}, Function, "log_chain"},
		{"the revision guard missing", dropTrigger("revision", "guard"), Trigger, "revision.guard"},
		{"the revision guard disabled", onTrigger("revision", "guard", func(tr *TriggerRow) { tr.Enabled = "D" }), Trigger, "revision.guard"},
		{"the revision guard on origin only", onTrigger("revision", "guard", func(tr *TriggerRow) { tr.Enabled = "O" }), Trigger, "revision.guard"},
		{"the revision guard with a WHEN clause", onTrigger("revision", "guard", func(tr *TriggerRow) { tr.When = true }), Trigger, "revision.guard"},
		{"the revision guard for one column", onTrigger("revision", "guard", func(tr *TriggerRow) { tr.Columns = "8" }), Trigger, "revision.guard"},
		{"the revision guard on UPDATE alone", onTrigger("revision", "guard", func(tr *TriggerRow) { tr.Type = 19 }), Trigger, "revision.guard"},
		{"the revision guard calling another function", onTrigger("revision", "guard", func(tr *TriggerRow) { tr.Function = "log_refuse" }), Trigger, "revision.guard"},
		{"the sealed keys' guard missing", dropTrigger("sealed_key", "guard"), Trigger, "sealed_key.guard"},
		{"a revision's TRUNCATE refusal missing", dropTrigger("revision", "refuse_statement"), Trigger, "revision.refuse_statement"},
		{"a file table's refusal missing", dropTrigger("overlay_file", "refuse_row"), Trigger, "overlay_file.refuse_row"},
		{"a trigger beside a file table's own", func(c *Catalogue, _ Matrix) {
			c.Triggers = append(c.Triggers, TriggerRow{Table: "content_file", Name: "chain", Function: "log_chain", Enabled: "A", Type: 7, OwnFunction: true})
		}, Trigger, "content_file.chain"},
		{"a trigger on a table with none", func(c *Catalogue, _ Matrix) {
			c.Triggers = append(c.Triggers, TriggerRow{Table: "schema_applied", Name: "guard", Function: "revision_guard", Enabled: "A", Type: 23, OwnFunction: true})
		}, Trigger, "schema_applied.guard"},
		{"the guard function a definer", func(c *Catalogue, _ Matrix) {
			for i := range c.Functions {
				if c.Functions[i].Name == "revision_guard" {
					c.Functions[i].Definer = true
				}
			}
		}, Function, "revision_guard"},
	} {
		t.Run(c.name, func(t *testing.T) {
			want := expected(t)
			cat := cleanCatalogue(t, want)
			c.change(&cat, want)
			got := Compare(cat, want)
			if !only(got, c.kind) {
				t.Fatalf("findings %v; want only %s", got, c.kind)
			}
			if got[0].Object != c.object {
				t.Errorf("the finding names %q, want %q", got[0].Object, c.object)
			}
		})
	}
}

func TestATokenColumnMayNarrowToAClosedList(t *testing.T) {
	for _, c := range []struct {
		def  string
		want bool
	}{
		{`CHECK ((event_type = ANY (ARRAY['session_started'::text, 'pack_loaded'::text])))`, true},
		{`CHECK ((event_type = 'session_started'::text))`, false},
		{`CHECK ((event_type = ANY (ARRAY['session started'::text, 'pack_loaded'::text])))`, false},
		{`CHECK ((modality = ANY (ARRAY['voice'::text, 'text'::text])))`, false}, // another column's list
		{`CHECK ((event_type ~ '^.*$'::text))`, false},
	} {
		if got := boundAllowed("event_type", c.def); got != c.want {
			t.Errorf("boundAllowed(event_type, %s) = %v, want %v", c.def, got, c.want)
		}
	}
	if boundAllowed("prev_hash", patternBound("prev_hash", tokenPattern)) {
		t.Error("a hash column accepts the token bound")
	}
	if !strings.Contains(patternBound("x", hashPattern), "::text") {
		t.Error("the rendered bound carries no ::text cast; Postgres 17 renders one")
	}
}

// TestTheScheduledLogsAreTheChainedLogs holds the schedule's append-only tables equal to
// the logs the gate requires triggers on. The migrator grants export its read of every
// append-only table the schedule holds, so one without a chain key would be read and
// unprotected.
func TestTheScheduledLogsAreTheChainedLogs(t *testing.T) {
	scheduled := logsOf(realSchedule(t))
	if len(scheduled) != len(lifetime.ChainKeys) {
		t.Errorf("the schedule holds %d append-only tables; lifetime declares %d chain keys", len(scheduled), len(lifetime.ChainKeys))
	}
	for _, log := range scheduled {
		if _, ok := lifetime.ChainKeys[log]; !ok {
			t.Errorf("%s is append-only in the schedule and has no chain key", log)
		}
	}
}
