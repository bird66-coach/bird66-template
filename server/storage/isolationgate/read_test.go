package isolationgate

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
)

// readAfter makes the plant in a transaction of its own, as the owner role unless
// superuser is set, reads and compares, and rolls everything back.
func readAfter(t *testing.T, db *sql.DB, prefix string, superuser bool, plant ...string) []Finding {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	setup := []string{`SET LOCAL search_path TO ` + quote(migrate.Schema)}
	if !superuser {
		setup = append([]string{`SET LOCAL ROLE ` + quote(roles.Name(prefix, roles.Owner))}, setup...)
	}
	for _, s := range append(append(setup, plant...), `SET LOCAL ROLE NONE`) {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	sched := realSchedule(t)
	cat, err := Read(ctx, tx, migrate.Schema, prefix, sched)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return Compare(cat, Expected(prefix, migrate.Schema, sched))
}

func TestTheMigratedChainReadsClean(t *testing.T) {
	db, _, prefix := migrated(t)
	if got := readAfter(t, db, prefix, true); len(got) != 0 {
		t.Errorf("findings on the migrated chain: %v", got)
	}
}

// want is one finding a plant must produce: its kind, role (a kind, or "public"), object,
// privilege, and a fragment of its detail.
type want struct {
	kind      Kind
	role      string
	object    string
	privilege string
	detail    string
}

func holds(fs []Finding, prefix string, w want) bool {
	role := w.role
	if role != "" && role != "public" && role != EveryRole && !strings.HasPrefix(role, prefix) {
		role = roles.Name(prefix, roles.Kind(role))
	}
	for _, f := range fs {
		if f.Kind == w.kind && f.Role == role && f.Object == w.object && f.Privilege == w.privilege && strings.Contains(f.Detail, w.detail) {
			return true
		}
	}
	return false
}

func TestEachPlantIsFoundAsItsKind(t *testing.T) {
	db, _, prefix := migrated(t)
	sched := realSchedule(t)
	name := func(k roles.Kind) string { return quote(roles.Name(prefix, k)) }
	conv, export, identity, deletion := name(roles.Conversation), name(roles.Export), name(roles.Identity), name(roles.Deletion)
	var database string
	if err := db.QueryRowContext(context.Background(), `SELECT current_database()`).Scan(&database); err != nil {
		t.Fatal(err)
	}
	// A member-linked table comes from the schedule, never a literal; row 19 of the
	// mutation table touches the consent key table, so this one must be another.
	firstLinked := sched.MemberLinkedTables()[0]
	if firstLinked == sched.MemberLinkedTables()[len(sched.MemberLinkedTables())-1] {
		t.Fatal("the schedule has one member-linked table")
	}
	for _, tbl := range sched.Tables {
		if tbl.Name == firstLinked && len(tbl.Columns) > 0 && tbl.Columns[0].Name == "consent_pseudonym" {
			t.Fatalf("the first member-linked table is the consent key table")
		}
	}
	outsider := quote(prefix + "outsider")

	cases := []struct {
		name      string
		superuser bool
		plant     []string
		want      []want
	}{
		{"self-test: " + plants[0].name, false, []string{plants[0].statement(prefix)},
			[]want{{Privilege, string(roles.Conversation), "table safety_log", "SELECT", "held"}}},
		{"self-test: " + plants[1].name, false, []string{plants[1].statement(prefix)},
			[]want{{Privilege, string(roles.Console), "table event_log", "INSERT", "held"}}},
		{"self-test: " + plants[2].name, false, []string{plants[2].statement(prefix)},
			[]want{{Trigger, "", "suppression_log.refuse_statement", "", "enabled"}}},
		{"self-test: " + plants[3].name, false, []string{plants[3].statement(prefix)},
			[]want{{FreeText, "", "safety_log.gate_note", "", "no known class"}}},
		{"self-test: " + plants[4].name, false, []string{plants[4].statement(prefix)},
			[]want{{Trigger, "", "revision.guard", "", "enabled"}}},
		{"self-test: " + plants[5].name, false, []string{plants[5].statement(prefix)},
			[]want{{Privilege, string(roles.Console), "column revision.author", "UPDATE", "held"}}},
		{"the revision guard for an UPDATE of status only", false, []string{
			`DROP TRIGGER guard ON revision`,
			`CREATE TRIGGER guard BEFORE INSERT OR UPDATE OF status ON revision FOR EACH ROW EXECUTE FUNCTION revision_guard()`,
			`ALTER TABLE revision ENABLE ALWAYS TRIGGER guard`,
		}, []want{{Trigger, "", "revision.guard", "", "some columns"}}},
		{"a trigger beside a revision's own", false, []string{
			`CREATE TRIGGER gate_extra BEFORE INSERT ON revision FOR EACH ROW EXECUTE FUNCTION revision_guard()`,
		}, []want{{Trigger, "", "revision.gate_extra", "", "not one of the table's own"}}},
		{"the sealed keys' guard dropped", false, []string{`DROP TRIGGER guard ON sealed_key`},
			[]want{{Trigger, "", "sealed_key.guard", "", "missing"}}},
		{"UPDATE on the whole of a sealed key", false, []string{`GRANT UPDATE ON sealed_key TO ` + quote(roles.Name(prefix, roles.Identity))},
			[]want{{Privilege, string(roles.Identity), "table sealed_key", "UPDATE", "held"}}},
		{"a trigger on a table with none", false, []string{
			`CREATE TRIGGER gate_extra BEFORE INSERT ON operator_user FOR EACH ROW EXECUTE FUNCTION log_refuse()`,
		}, []want{{Trigger, "", "operator_user.gate_extra", "", "not a log"}}},
		{"a column SELECT on safety_log", false, []string{`GRANT SELECT (event_type) ON safety_log TO ` + conv},
			[]want{{Privilege, string(roles.Conversation), "column safety_log.event_type", "SELECT", "held"}}},
		{"a grant option held by export", false, []string{`GRANT SELECT ON event_log TO ` + export + ` WITH GRANT OPTION`},
			[]want{
				{Privilege, string(roles.Export), "table event_log", "SELECT WITH GRANT OPTION", "held"},
				{Grantee, string(roles.Export), "event_log", "SELECT", "grantable"},
			}},
		{"a grant to a role outside the six", true, []string{
			`CREATE ROLE ` + outsider + ` NOLOGIN`,
			`GRANT SELECT ON event_log TO ` + outsider,
		}, []want{{Grantee, prefix + "outsider", "event_log", "SELECT", "outside the six"}}},
		{"a membership", true, []string{`GRANT ` + export + ` TO ` + conv},
			[]want{{Membership, "", "", "", "is a member of"}}},
		{"a PUBLIC SELECT on event_log", false, []string{`GRANT SELECT ON event_log TO PUBLIC`},
			[]want{{Privilege, "public", "table event_log", "SELECT", "held"}}},
		{"a default privilege", false, []string{`ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO ` + conv},
			[]want{{DefaultPrivilege, "", "", "", ""}}},
		{"an owner view over safety_log", false, []string{
			`CREATE VIEW gate_view AS SELECT * FROM safety_log`,
			`GRANT SELECT ON gate_view TO ` + conv,
		}, []want{{Privilege, string(roles.Conversation), "table gate_view", "SELECT", "held"}}},
		{"a definer function returning safety_log rows", false, []string{
			`CREATE FUNCTION gate_read() RETURNS SETOF safety_log LANGUAGE sql SECURITY DEFINER AS $$ SELECT * FROM safety_log $$`,
			`REVOKE ALL ON FUNCTION gate_read() FROM PUBLIC`,
			`GRANT EXECUTE ON FUNCTION gate_read() TO ` + conv,
		}, []want{{Function, "", "gate_read", "", "not one of the chain's"}}},
		{"a function PUBLIC may execute", false, []string{
			`CREATE FUNCTION gate_open() RETURNS int LANGUAGE sql AS $$ SELECT 1 $$`,
		}, []want{{Privilege, "public", "routine gate_open", "EXECUTE", "held"}}},
		{"a dropped chain trigger", false, []string{`DROP TRIGGER chain ON event_log`},
			[]want{{Trigger, "", "event_log.chain", "", "missing"}}},
		{"refuse_row enabled on origin only", false, []string{`ALTER TABLE event_log ENABLE TRIGGER refuse_row`},
			[]want{{Trigger, "", "event_log.refuse_row", "", "enabled"}}},
		{"log_chain without SECURITY DEFINER", false, []string{`ALTER FUNCTION log_chain() SECURITY INVOKER`},
			[]want{{Function, "", "log_chain", "", "SECURITY DEFINER"}}},
		{"an append function's search_path reset", false, []string{
			`ALTER FUNCTION append_event_log(text, text, text, text, text, text, text) RESET search_path`,
		}, []want{{Function, "", "append_event_log", "", "settings"}}},
		{"refuse_row with a WHEN clause", false, []string{
			`DROP TRIGGER refuse_row ON event_log`,
			`CREATE TRIGGER refuse_row BEFORE UPDATE OR DELETE ON event_log FOR EACH ROW WHEN (false) EXECUTE FUNCTION log_refuse()`,
			`ALTER TABLE event_log ENABLE ALWAYS TRIGGER refuse_row`,
		}, []want{{Trigger, "", "event_log.refuse_row", "", "WHEN"}}},
		{"refuse_statement for an UPDATE of one column", false, []string{
			`DROP TRIGGER refuse_statement ON event_log`,
			`CREATE TRIGGER refuse_statement BEFORE UPDATE OF chain_seq OR DELETE OR TRUNCATE ON event_log FOR EACH STATEMENT EXECUTE FUNCTION log_refuse()`,
			`ALTER TABLE event_log ENABLE ALWAYS TRIGGER refuse_statement`,
		}, []want{{Trigger, "", "event_log.refuse_statement", "", "some columns"}}},
		{"refuse_row calling a namesake outside the schema", true, []string{
			`CREATE SCHEMA gate_elsewhere`,
			`CREATE FUNCTION gate_elsewhere.log_refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$`,
			`DROP TRIGGER refuse_row ON event_log`,
			`CREATE TRIGGER refuse_row BEFORE UPDATE OR DELETE ON event_log FOR EACH ROW EXECUTE FUNCTION gate_elsewhere.log_refuse()`,
			`ALTER TABLE event_log ENABLE ALWAYS TRIGGER refuse_row`,
		}, []want{{Trigger, "", "event_log.refuse_row", "", "outside the schema"}}},
		{"log_chain's lock wait unbounded", false, []string{`ALTER FUNCTION log_chain() RESET lock_timeout`},
			[]want{{Function, "", "log_chain", "", "settings"}}},
		{"a text[] column on a log", false, []string{`ALTER TABLE safety_log ADD COLUMN gate_notes text[]`},
			[]want{{FreeText, "", "safety_log.gate_notes", "", "type text[]"}}},
		{"a setting for every role in the database", true, []string{`ALTER DATABASE ` + quote(database) + ` SET default_transaction_isolation = 'serializable'`},
			[]want{{RoleSetting, EveryRole, "", "", "set for every role"}}},
		{"a bound dropped from version", false, []string{`ALTER TABLE event_log DROP CONSTRAINT event_log_version_bound`},
			[]want{{FreeText, "", "event_log.version", "", "0 CHECKs"}}},
		{"a bound on version loosened", false, []string{
			`ALTER TABLE event_log DROP CONSTRAINT event_log_version_bound`,
			`ALTER TABLE event_log ADD CONSTRAINT event_log_version_bound CHECK (length(version) < 100000)`,
		}, []want{{FreeText, "", "event_log.version", "", "not a bound of its class"}}},
		{"a DELETE granted to identity", false, []string{`GRANT DELETE ON ` + quote(firstLinked) + ` TO ` + identity},
			[]want{{Privilege, string(roles.Identity), "table " + firstLinked, "DELETE", "held"}}},
		{"a TRUNCATE granted to deletion", false, []string{`GRANT TRUNCATE ON event_log TO ` + deletion},
			[]want{{Privilege, string(roles.Deletion), "table event_log", "TRUNCATE", "held"}}},
		{"CREATEDB on conversation", true, []string{`ALTER ROLE ` + conv + ` CREATEDB`},
			[]want{{RoleAttribute, string(roles.Conversation), "", "", "CreateDB:true"}}},
		{"a second setting on conversation", true, []string{`ALTER ROLE ` + conv + ` IN DATABASE ` + quote(database) + ` SET statement_timeout = 0`},
			[]want{{RoleSetting, string(roles.Conversation), "", "", "held, not expected: this statement_timeout=0"}}},
		{"a grant passed on by export", true, []string{
			`GRANT SELECT ON event_log TO ` + export + ` WITH GRANT OPTION`,
			`SET LOCAL ROLE ` + export,
			`GRANT SELECT ON event_log TO ` + conv,
			`RESET ROLE`,
		}, []want{
			{Grantee, string(roles.Conversation), "event_log", "SELECT", "granted by " + roles.Name(prefix, roles.Export)},
			{Privilege, string(roles.Conversation), "table event_log", "SELECT", "held"},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := readAfter(t, db, prefix, c.superuser, c.plant...)
			for _, w := range c.want {
				if !holds(got, prefix, w) {
					t.Errorf("no %s finding %+v among %v", w.kind, w, got)
				}
			}
		})
	}
	if got := readAfter(t, db, prefix, true); len(got) != 0 {
		t.Errorf("after every plant was rolled back: %v", got)
	}
}
