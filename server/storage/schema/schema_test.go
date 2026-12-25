package schema

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"mentor.example/server/storage/dbtest"
)

func TestApplyIsIdempotentAndRecordsWhatItApplied(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()

	applied, err := Apply(ctx, db)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if len(applied) == 0 {
		t.Fatal("expected the shipped schema files to be applied")
	}

	// The runner records filename, checksum and timestamp: the record AD-20's readiness
	// check reads.
	history, err := History(ctx, db)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(history) != len(applied) {
		t.Fatalf("history has %d rows for %d applied files", len(history), len(applied))
	}
	for _, h := range history {
		if h.Filename == "" || h.Checksum == "" || h.AppliedAt == "" {
			t.Fatalf("incomplete tracking row: %+v", h)
		}
	}

	// A clean re-run applies nothing and errors on nothing: idempotent apply.
	again, err := Apply(ctx, db)
	if err != nil {
		t.Fatalf("second Apply: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("second Apply re-applied %v; an already-applied file is not re-run", again)
	}
}

// TestRefusesReapplicationOfAChangedFile: silent drift between what a schema file says
// and what the database contains is the state AD-8's "applied migrations are never
// edited" exists to prevent.
func TestRefusesReapplicationOfAChangedFile(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()

	first := fstest.MapFS{
		"sql/0001_a.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE probe_a (id integer)`)},
	}
	if _, err := apply(ctx, db, first, "sql"); err != nil {
		t.Fatalf("first apply: %v", err)
	}

	changed := fstest.MapFS{
		"sql/0001_a.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE probe_a (id bigint)`)},
	}
	_, err := apply(ctx, db, changed, "sql")
	if !errors.Is(err, ErrChanged) {
		t.Fatalf("a changed already-applied file must fail loudly; got %v", err)
	}
}

// TestRefusesOutOfOrderApplication: failing loudly beats skipping, because a skipped
// file is an invisible divergence.
func TestRefusesOutOfOrderApplication(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()

	later := fstest.MapFS{
		"sql/0002_b.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE probe_b (id integer)`)},
	}
	if _, err := apply(ctx, db, later, "sql"); err != nil {
		t.Fatalf("apply 0002: %v", err)
	}

	// 0001 turns up afterwards: it sorts before an already-applied file.
	backfill := fstest.MapFS{
		"sql/0001_a.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE probe_a (id integer)`)},
		"sql/0002_b.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE probe_b (id integer)`)},
	}
	_, err := apply(ctx, db, backfill, "sql")
	if !errors.Is(err, ErrOutOfOrder) {
		t.Fatalf("an out-of-order file must fail loudly rather than be skipped; got %v", err)
	}
}

// TestRefusesAVanishedFile: a file that was applied and has since disappeared leaves the
// database in a state no file describes.
func TestRefusesAVanishedFile(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()

	present := fstest.MapFS{
		"sql/0001_a.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE probe_a (id integer)`)},
	}
	if _, err := apply(ctx, db, present, "sql"); err != nil {
		t.Fatalf("apply: %v", err)
	}
	// 0001 has gone; a later file remains, so the directory still exists and the only
	// thing wrong is that an applied file is missing.
	vanished := fstest.MapFS{
		"sql/0002_b.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE probe_b (id integer)`)},
	}
	_, err := apply(ctx, db, vanished, "sql")
	if !errors.Is(err, ErrChanged) {
		t.Fatalf("a vanished applied file must fail loudly; got %v", err)
	}
}

// TestAppliedFileFailureIsAtomic: a file that errors leaves no tracking row behind, so
// the history never claims something was applied that was not.
func TestAppliedFileFailureIsAtomic(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()

	broken := fstest.MapFS{
		"sql/0001_broken.sql": &fstest.MapFile{Data: []byte(`THIS IS NOT SQL`)},
	}
	if _, err := apply(ctx, db, broken, "sql"); err == nil {
		t.Fatal("a broken file must fail")
	}
	history, err := History(ctx, db)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	for _, h := range history {
		if h.Filename == "0001_broken.sql" {
			t.Fatal("a failed file was recorded as applied")
		}
	}
}

// sqlComment is a SQL line comment, to the end of its line.
var sqlComment = regexp.MustCompile(`--[^\n]*`)

// normaliseSQL strips line comments and collapses whitespace, so two statements compare
// equal when they say the same thing however they are laid out.
func normaliseSQL(s string) string {
	return strings.Join(strings.Fields(sqlComment.ReplaceAllString(s, "")), " ")
}

// chainNames returns the sorted .sql names of the embedded chain.
func chainNames(t *testing.T) []string {
	t.Helper()
	entries, err := fs.ReadDir(files, "sql")
	if err != nil {
		t.Fatalf("read the embedded chain: %v", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

// TestTheFirstMigrationIsTheTrackingTable holds 0001 equal to trackingTable. The runner
// creates the table itself before it reads the chain, so 0001 changes nothing when
// applied; it is there so the chain states the whole schema, and this stops the two
// drifting apart (AD-8).
func TestTheFirstMigrationIsTheTrackingTable(t *testing.T) {
	body, err := fs.ReadFile(files, "sql/0001_schema_applied.sql")
	if err != nil {
		t.Fatalf("read 0001: %v", err)
	}
	if normaliseSQL(string(body)) != normaliseSQL(trackingTable) {
		t.Fatalf("0001_schema_applied.sql has drifted from trackingTable")
	}
}

// TestTheChainHoldsOnlyTablesAndKeys holds what the schema gate does not read: the
// migrated chain carries tables, their primary and unique keys, the tracking table's one
// default, the four logs' protections from 0003 and 0004 (their bounds, their three triggers
// each and the eight functions), and the revision tables' from 0005 (the five foreign keys,
// the eight CHECKs, the eleven triggers and the guard's one function), 0006 (two CHECKs),
// 0007 (one CHECK, one function and its one index), 0008 (two CHECKs), 0009 (two CHECKs), 0010
// (five CHECKs, on the member row and the sealed keys), 0011 (two CHECKs and a foreign key, on
// a passkey), 0012 (three CHECKs, a foreign key, two functions and one trigger, on the host
// link and the sealed keys) and 0013 (two CHECKs, on the consent key, and one function with its
// one index), and nothing else. So no CHECK, default, function,
// trigger or type of the chain that stood here before comes back (FR-3), and no other
// index stands beside the keys' own. The gate holds the tables and
// their columns to the schedule, and the isolation gate the functions, the triggers and the
// logs' bounds. It reads only the migrated schema, because other tests create schemas in
// the same database at the same time.
func TestTheChainHoldsOnlyTablesAndKeys(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	const ns = "current_schema()::regnamespace"
	strs := func(query string) []string {
		t.Helper()
		rows, err := db.QueryContext(ctx, strings.ReplaceAll(query, "{ns}", ns))
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var v string
			if err := rows.Scan(&v); err != nil {
				t.Fatalf("%s: %v", query, err)
			}
			out = append(out, v)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return out
	}
	same := func(what string, got, want []string) {
		t.Helper()
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s: got %q, want %q", what, got, want)
		}
	}

	same("functions", strs(`SELECT proname FROM pg_proc WHERE pronamespace = {ns} ORDER BY proname COLLATE "C"`), []string{
		"append_consent_record", "append_event_log", "append_safety_log", "append_suppression_log",
		"front_door_events", "log_chain", "log_refuse", "log_row_hash", "next_revocation_seq", "revision_guard", "revision_was_served",
		"sealed_key_guard", "verify_chain",
	})
	var triggers []string
	for _, log := range []string{"consent_record", "event_log", "safety_log", "suppression_log"} {
		for _, tg := range []string{"chain", "refuse_row", "refuse_statement"} {
			triggers = append(triggers, log+"."+tg)
		}
	}
	triggers = append(triggers, "revision.guard", "revision.refuse_row", "revision.refuse_statement", "sealed_key.guard")
	for _, table := range []string{"configuration_file", "content_file", "overlay_file", "processor_terms_file"} {
		triggers = append(triggers, table+".refuse_row", table+".refuse_statement")
	}
	sort.Strings(triggers)
	// A foreign key makes triggers of its own, with generated names: they are not the chain's.
	same("triggers", strs(`SELECT c.relname || '.' || t.tgname FROM pg_trigger t JOIN pg_class c ON c.oid = t.tgrelid WHERE c.relnamespace = {ns} AND NOT t.tgisinternal ORDER BY c.relname || '.' || t.tgname COLLATE "C"`), triggers)
	// A table's own row type, and that type's array, go with the table.
	same("types", strs(`SELECT t.typname FROM pg_type t WHERE t.typnamespace = {ns}
		AND NOT EXISTS (SELECT 1 FROM pg_class c WHERE c.reltype = t.oid AND c.relkind IN ('r', 'p'))
		AND NOT EXISTS (SELECT 1 FROM pg_type e JOIN pg_class c ON c.reltype = e.oid AND c.relkind IN ('r', 'p') WHERE e.typarray = t.oid)
		ORDER BY 1`), nil)
	// contype 'n' keeps this true on Postgres 18, which records NOT NULL as constraints.
	// Every text column of a log carries one bound; revision, content_file, configuration_file,
	// overlay_file and processor_terms_file carry the vocabulary of their first writer, and so do
	// member, member_credential, host_link, sealed_key and consent_key; nothing else carries a CHECK. The
	// foreign keys are the five that tie a revision to its parent and each file to its revision,
	// and the two that tie a passkey and a host link to their member.
	var bounds []string
	for _, b := range []string{
		"consent_record_chain_hash", "consent_record_consent_kind", "consent_record_consent_pseudonym",
		"consent_record_prev_hash", "consent_record_version",
		"event_log_chain_hash", "event_log_event_type", "event_log_modality", "event_log_pack_hash",
		"event_log_prev_hash", "event_log_prompt_hash", "event_log_pseudonym", "event_log_session_id",
		"event_log_version",
		"safety_log_chain_hash", "safety_log_classifier_route", "safety_log_event_type",
		"safety_log_prev_hash", "safety_log_pseudonym", "safety_log_served_country",
		"safety_log_served_region", "safety_log_statement_id",
		"suppression_log_chain_hash", "suppression_log_filter_rule_id", "suppression_log_prev_hash",
		"suppression_log_pseudonym",
	} {
		bounds = append(bounds, b+"_bound c")
	}
	for _, b := range []string{
		"configuration_file_path", "configuration_file_sha256", "consent_key_consent_pseudonym",
		"content_file_path", "content_file_sha256",
		"host_link_host_issuer", "host_link_host_member_id",
		"member_credential_credential_id", "member_credential_public_key",
		"member_login_identifier", "member_member_id", "member_pseudonym",
		"overlay_file_path", "overlay_file_sha256",
		"processor_terms_file_path", "processor_terms_file_sha256",
		"revision_author", "revision_change_kind", "revision_commit_sha", "revision_content_hash", "revision_parent_id",
		"revision_revision_id", "revision_status",
		"sealed_key_key_id", "sealed_key_purpose",
	} {
		bounds = append(bounds, b+"_bound c")
	}
	for _, k := range []string{
		"configuration_file_revision_id", "content_file_revision_id", "host_link_member_id", "member_credential_member_id",
		"overlay_file_revision_id", "processor_terms_file_revision_id", "revision_parent_id",
	} {
		bounds = append(bounds, k+"_fkey f")
	}
	bounds = append(bounds, "consent_key_one_identity c", "sealed_key_retirement_whole c")
	sort.Strings(bounds)
	same("constraints other than keys", strs(`SELECT conname || ' ' || contype::text FROM pg_constraint WHERE connamespace = {ns} AND contype NOT IN ('p', 'u', 'n') ORDER BY conname COLLATE "C"`), bounds)
	same("indexes other than the keys' own", strs(`SELECT i.relname FROM pg_class i WHERE i.relnamespace = {ns} AND i.relkind IN ('i', 'I')
		AND NOT EXISTS (SELECT 1 FROM pg_constraint k WHERE k.conindid = i.oid AND k.contype IN ('p', 'u')) ORDER BY 1`), []string{"event_log_front_door", "event_log_revision_served"})
	same("column defaults", strs(`SELECT c.relname || '.' || a.attname FROM pg_attrdef d JOIN pg_class c ON c.oid = d.adrelid JOIN pg_attribute a ON a.attrelid = d.adrelid AND a.attnum = d.adnum WHERE c.relnamespace = {ns} ORDER BY 1`),
		[]string{"schema_applied.applied_at"})
	same("comments", strs(`SELECT description FROM pg_description WHERE objoid IN (SELECT oid FROM pg_class WHERE relnamespace = {ns} UNION SELECT oid FROM pg_constraint WHERE connamespace = {ns} UNION SELECT {ns}::oid) ORDER BY 1`), nil)
	same("rules", strs(`SELECT r.rulename FROM pg_rewrite r JOIN pg_class c ON c.oid = r.ev_class WHERE c.relnamespace = {ns} ORDER BY 1`), nil)
	same("policies", strs(`SELECT p.polname FROM pg_policy p JOIN pg_class c ON c.oid = p.polrelid WHERE c.relnamespace = {ns} ORDER BY 1`), nil)
	same("extended statistics", strs(`SELECT stxname FROM pg_statistic_ext WHERE stxnamespace = {ns} ORDER BY 1`), nil)
	// COLLATE "C" orders bytes, as chainNames and the runner do, whatever the database's
	// default collation.
	same("rows", strs(`SELECT filename FROM schema_applied ORDER BY filename COLLATE "C"`), chainNames(t))
	// A migration writes no row of its own: every other table of the chain is empty.
	var filled []string
	for _, table := range strs(`SELECT relname FROM pg_class WHERE relnamespace = {ns} AND relkind = 'r' AND relname <> 'schema_applied' ORDER BY relname COLLATE "C"`) {
		var n int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM `+table).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if n > 0 {
			filled = append(filled, table)
		}
	}
	same("tables holding rows", filled, nil)
}

// TestRefusesReapplicationOfAChangedFileInTheEmbeddedChain is AC 4's equivalent against
// the shipped chain. TestRefusesReapplicationOfAChangedFile proves the rule on a chain of
// its own; this proves the embedded chain is under it: a faithful copy runs nothing, and
// the copy with one byte of 0001 changed is refused.
func TestRefusesReapplicationOfAChangedFileInTheEmbeddedChain(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := apply(ctx, db, files, "sql"); err != nil {
		t.Fatalf("apply the embedded chain: %v", err)
	}

	copyChain := func() fstest.MapFS {
		t.Helper()
		out := fstest.MapFS{}
		for _, name := range chainNames(t) {
			body, err := fs.ReadFile(files, "sql/"+name)
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			out["sql/"+name] = &fstest.MapFile{Data: body}
		}
		return out
	}

	ran, err := apply(ctx, db, copyChain(), "sql")
	if err != nil || len(ran) != 0 {
		t.Fatalf("a faithful copy of the applied chain must run nothing and refuse nothing; ran %v, err %v", ran, err)
	}

	changed := copyChain()
	first := changed["sql/0001_schema_applied.sql"]
	data := append([]byte(nil), first.Data...)
	data[0] ^= 0x01
	changed["sql/0001_schema_applied.sql"] = &fstest.MapFile{Data: data}
	if _, err := apply(ctx, db, changed, "sql"); !errors.Is(err, ErrChanged) {
		t.Fatalf("0001 changed by one byte after it was applied must be refused with ErrChanged; got %v", err)
	}
}

// lineageRow is one row of LINEAGE.md's table: number, file name, class, what became of
// it, and the old file's SHA-256.
var lineageRow = regexp.MustCompile(`(?m)^\| (\d{4}) \| ` + "`" + `(\d{4}_[a-z0-9_.-]+\.sql)` + "`" +
	` \| (carried|dropped|archived) \| (.+) \| ` + "`" + `([0-9a-f]{64})` + "`" + ` \|$`)

// TestTheLineageNamesEveryOldMigration holds the lineage record's shape (FR-3): every one
// of the 75 old migrations, in order, each in one of the three classes, each carried row
// naming the story and the FRs that bring its purpose back, and no old name reused by the
// new chain.
func TestTheLineageNamesEveryOldMigration(t *testing.T) {
	body, err := os.ReadFile("sql/LINEAGE.md")
	if err != nil {
		t.Fatalf("read the lineage record: %v", err)
	}
	rows := lineageRow.FindAllStringSubmatch(string(body), -1)
	if len(rows) != 75 {
		t.Fatalf("the lineage record has %d rows; the old chain was 75 files", len(rows))
	}

	classes := map[string]int{}
	for i, r := range rows {
		want := fmt.Sprintf("%04d", i+1)
		if r[1] != want || !strings.HasPrefix(r[2], want+"_") {
			t.Errorf("row %d is numbered %s for %s; want %s", i+1, r[1], r[2], want)
		}
		classes[r[3]]++
		if r[3] == "carried" && (!strings.Contains(r[4], "Story 2.") || !strings.Contains(r[4], "FR-")) {
			t.Errorf("%s is carried but does not name the story and the FRs that bring it back: %s", r[2], r[4])
		}
	}
	if classes["carried"] != 6 || classes["dropped"] != 10 || classes["archived"] != 59 {
		t.Errorf("classes: %d carried, %d dropped, %d archived; want 6, 10, 59",
			classes["carried"], classes["dropped"], classes["archived"])
	}

	current := map[string]bool{}
	for _, name := range chainNames(t) {
		current[name] = true
	}
	for _, r := range rows {
		if current[r[2]] {
			t.Errorf("the new chain reuses the old file name %s", r[2])
		}
	}
}
