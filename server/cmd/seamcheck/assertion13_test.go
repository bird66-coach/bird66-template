package main

import (
	"strings"
	"testing"
)

// twoTables classes member_turn as member-linked and event_log as pseudonymous.
const twoTables = `{"rows":[
{"row":"Record: member turns","class":"member_linked","fields":["member identifier"],"permitted_by":"x"},
{"row":"Event log","class":"pseudonymous_append_only","fields":["time"],"permitted_by":"x"},
{"row":"Revision","class":"operator_and_instance","fields":["status"],"permitted_by":"x"}],
"tables":[
{"name":"member_turn","row":"Record: member turns","columns":[{"name":"member_id","type":"text","not_null":true,"fields":["member identifier"]}]},
{"name":"event_log","row":"Event log","columns":[{"name":"recorded_at","type":"timestamp with time zone","not_null":true,"fields":["time"]}]},
{"name":"revision","row":"Revision","columns":[{"name":"status","type":"text","not_null":true,"fields":["status"]}]}]}`

// storeFunc is a storage package with one function running query; params is its extra
// parameter list.
func storeFunc(pkg, params, query string) string {
	return "package " + pkg + `

import "context"

type MemberID string

func run(ctx context.Context, c *Conn` + params + `) error {
	_, err := c.ExecContext(ctx, ` + query + `)
	return err
}
`
}

// TestSeamOneIsKeyedToTheSchedule holds assertion 13 to the schedule's classes: a
// statement naming only pseudonymous or operator tables needs no member identifier; one
// naming a member-linked table, a table the schedule lacks, or no table the check can
// read, does.
func TestSeamOneIsKeyedToTheSchedule(t *testing.T) {
	with := func(path, body string) map[string]string {
		return map[string]string{scheduleFile: twoTables, path: body}
	}
	const store = "storage/store/store.go"
	cases := []struct {
		label string
		files map[string]string
		want  int
	}{
		{"a pseudonymous table without a MemberID", with(store, storeFunc("store", "", "`SELECT count(*) FROM event_log`")), 0},
		{"a member-linked table without a MemberID", with(store, storeFunc("store", "", "`SELECT count(*) FROM member_turn`")), 1},
		{"a member-linked table with a MemberID", with(store, storeFunc("store", ", id MemberID", "`SELECT count(*) FROM member_turn WHERE member_id = $1`, id")), 0},
		{"a qualified member-linked table", with(store, storeFunc("store", "", "`SELECT count(*) FROM instance.member_turn`")), 1},
		{"a table the schedule lacks", with(store, storeFunc("store", "", "`SELECT count(*) FROM elsewhere`")), 1},
		{"a query held in a variable", with(store, storeFunc("store", ", q string", "q")), 1},
		{"storage/schemagate naming a member-linked table", with("storage/schemagate/g.go", storeFunc("schemagate", "", "`SELECT count(*) FROM member_turn`")), 1},
		{"storage/schemagate naming a qualified member-linked table", with("storage/schemagate/g.go", storeFunc("schemagate", "", "`SELECT count(*) FROM instance.member_turn`")), 1},
		{"storage/schemagate naming revision", with("storage/schemagate/g.go", storeFunc("schemagate", "", "`ALTER TABLE revision ADD COLUMN gate_plant text`")), 0},
		{"storage/schemagate reading the catalogue", with("storage/schemagate/g.go", storeFunc("schemagate", "", "`SELECT relname FROM pg_class`")), 0},
		{"storage/schemagate naming a quoted member-linked table", with("storage/schemagate/g.go", storeFunc("schemagate", "", "`SELECT words FROM \"member_turn\"`")), 1},
		{"storage/schemagate naming a quoted qualified member-linked table", with("storage/schemagate/g.go", storeFunc("schemagate", "", "`SELECT words FROM instance.\"member_turn\"`")), 1},
		{"storage/schemagate truncating a member-linked table", with("storage/schemagate/g.go", storeFunc("schemagate", "", "`TRUNCATE member_turn`")), 1},
		{"storage/schemagate truncating a member-linked table with TABLE", with("storage/schemagate/g.go", storeFunc("schemagate", "", "`TRUNCATE TABLE member_turn`")), 1},
		{"storage/schemagate copying a member-linked table", with("storage/schemagate/g.go", storeFunc("schemagate", "", "`COPY member_turn TO STDOUT`")), 1},
		{"storage/schemagate locking a member-linked table", with("storage/schemagate/g.go", storeFunc("schemagate", "", "`LOCK TABLE member_turn`")), 1},
		{"storage/isolationgate naming a member-linked table", with("storage/isolationgate/g.go", storeFunc("isolationgate", "", "`SELECT count(*) FROM member_turn`")), 1},
		{"storage/isolationgate reading the catalogue", with("storage/isolationgate/g.go", storeFunc("isolationgate", "", "`SELECT relname FROM pg_class`")), 0},
		{"a log's append call without a MemberID", with(store, storeFunc("store", "", "`SELECT append_event_log($1)`, 1")), 0},
		{"a qualified append call without a MemberID", with(store, storeFunc("store", "", "`SELECT instance.append_event_log($1)`, 1")), 0},
		{"an append call naming a member-linked table", with(store, storeFunc("store", "", "`SELECT append_member_turn($1)`, 1")), 1},
		{"an append call naming no scheduled table", with(store, storeFunc("store", "", "`SELECT append_nowhere($1)`, 1")), 1},
		{"a pseudonymous literal beside a query held in a variable", with(store, `package store

import "context"

func run(ctx context.Context, c *Conn, q string) error {
	if _, err := c.ExecContext(ctx, `+"`SELECT count(*) FROM event_log`"+`); err != nil {
		return err
	}
	_, err := c.ExecContext(ctx, q)
	return err
}
`), 1},
		{"a pseudonymous literal beside a query built from pieces", with(store, `package store

import "context"

func run(ctx context.Context, c *Conn, table string) error {
	if _, err := c.ExecContext(ctx, `+"`SELECT count(*) FROM event_log`"+`); err != nil {
		return err
	}
	_, err := c.ExecContext(ctx, "SELECT words FROM "+table)
	return err
}
`), 1},
	}
	for _, c := range cases {
		expect(t, c.label, checkSeamOne, nameMemberID, c.files, c.want)
	}
}

// TestSeamOneRefusesATreeWithoutASchedule: without a schedule no table can be told
// member-linked. The function here takes a MemberID, so only the missing schedule can
// make the case red.
func TestSeamOneRefusesATreeWithoutASchedule(t *testing.T) {
	body := storeFunc("store", ", id MemberID", "`SELECT 1 FROM member_turn WHERE member_id = $1`, id")
	for label, sched := range map[string]string{
		"no schedule":          "-",
		"a malformed schedule": `{"rows":[],"surplus":1}`,
		"a class typo":         strings.Replace(twoTables, `"class":"member_linked"`, `"class":"member-linked"`, 1),
	} {
		got := checkSeamOne(tree(t, map[string]string{scheduleFile: sched, "storage/store/store.go": body}))
		if len(got) != 1 || got[0].assertion != nameMemberID || !strings.Contains(got[0].pos+got[0].detail, scheduleFile) {
			t.Errorf("%s: want one breach naming %s, got %v", label, scheduleFile, got)
		}
	}
	clean := checkSeamOne(tree(t, map[string]string{scheduleFile: twoTables, "storage/store/store.go": body}))
	if len(clean) != 0 {
		t.Errorf("the control, with the schedule: %v", clean)
	}
}

// TestAMemberIsFoundByLoginInOnePlace holds AD-9's one exception to its bounds: the package,
// the parameter's type, the table, and a statement the check can read.
func TestAMemberIsFoundByLoginInOnePlace(t *testing.T) {
	// The member row, and a second member-linked table beside it.
	tables := strings.Replace(twoTables, `"tables":[`, `"tables":[
{"name":"member","row":"Record: member turns","columns":[{"name":"member_id","type":"text","not_null":true,"fields":["member identifier"]}]},`, 1)
	const (
		typed  = ", login LoginIdentifier"
		lookup = "`SELECT member_id FROM member WHERE login_identifier = $1`, login"
	)
	for _, c := range []struct {
		label, path, params, query string
		want                       int
	}{
		{"the lookup, in storage/member", "storage/member/member.go", typed, lookup, 0},
		{"the lookup by a plain string", "storage/member/member.go", ", login string", lookup, 1},
		{"the lookup in another storage package", "storage/operator/member.go", typed, lookup, 1},
		{"the lookup in a package beneath storage/member", "storage/member/other/member.go", typed, lookup, 1},
		{"a join on a second member-linked table", "storage/member/member.go", typed,
			"`SELECT m.member_id FROM member m JOIN member_turn t ON t.member_id = m.member_id WHERE m.login_identifier = $1`, login", 1},
		{"a second member-linked table after a comma", "storage/member/member.go", typed,
			"`SELECT m.member_id FROM member m, member_turn t WHERE m.login_identifier = $1`, login", 1},
		{"another member-linked table alone", "storage/member/member.go", typed,
			"`SELECT member_id FROM member_turn WHERE words = $1`, login", 1},
		{"a query held in a variable", "storage/member/member.go", typed + ", q string", "q, login", 1},
		{"a MemberID, as before", "storage/member/member.go", ", id MemberID",
			"`SELECT 1 FROM member WHERE member_id = $1`, id", 0},
	} {
		expect(t, c.label, checkSeamOne, nameMemberID, map[string]string{
			scheduleFile: tables, c.path: storeFunc("member", c.params, c.query),
		}, c.want)
	}
}

// TestAMemberIsFoundByHostIdentityInOnePlace holds the other half of the exception to the same
// bounds: a host's issuer and its identifier for a person, in the host link and nowhere else.
func TestAMemberIsFoundByHostIdentityInOnePlace(t *testing.T) {
	const row = `","row":"Record: member turns","columns":[{"name":"member_id","type":"text","not_null":true,"fields":["member identifier"]}]},`
	tables := strings.Replace(twoTables, `"tables":[`, `"tables":[{"name":"member`+row+`{"name":"host_link`+row, 1)
	const (
		store  = "storage/member/member.go"
		typed  = ", who HostIdentity"
		lookup = "`SELECT member_id FROM host_link WHERE host_issuer = $1 AND host_member_id = $2`, who.Issuer, who.Subject"
	)
	for _, c := range []struct {
		label, path, params, query string
		want                       int
	}{
		{"the lookup, in storage/member", store, typed, lookup, 0},
		{"the lookup by plain strings", store, ", issuer, subject string",
			"`SELECT member_id FROM host_link WHERE host_issuer = $1 AND host_member_id = $2`, issuer, subject", 1},
		{"the lookup in another storage package", "storage/operator/member.go", typed, lookup, 1},
		{"the lookup in a package beneath storage/member", "storage/member/other/member.go", typed, lookup, 1},
		{"a join on the member row", store, typed,
			"`SELECT m.member_id FROM host_link h JOIN member m ON m.member_id = h.member_id WHERE h.host_issuer = $1`, who.Issuer", 1},
		{"a second member-linked table after a comma", store, typed,
			"`SELECT h.member_id FROM host_link h, member_turn t WHERE h.host_issuer = $1`, who.Issuer", 1},
		{"the member row alone", store, typed, "`SELECT member_id FROM member WHERE login_identifier = $1`, who.Subject", 1},
		{"the host link by a login identifier", store, ", login LoginIdentifier",
			"`SELECT member_id FROM host_link WHERE host_member_id = $1`, login", 1},
		{"a query held in a variable", store, typed + ", q string", "q, who.Issuer", 1},
	} {
		expect(t, c.label, checkSeamOne, nameMemberID, map[string]string{
			scheduleFile: tables, c.path: storeFunc("member", c.params, c.query),
		}, c.want)
	}
}
