package schedule

import (
	"strings"
	"testing"

	"mentor.example/server/storage/schema"
)

// TestTheRealScheduleIsValid holds the schedule beside the migrations to its rules and to
// its shape, written out here, so that it is the test that fails first when the file loses
// a table, a column, a row or a phrase.
func TestTheRealScheduleIsValid(t *testing.T) {
	s, err := Parse(schema.ScheduleFile())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if bs := Validate(s); len(bs) != 0 {
		t.Fatalf("the schedule breaks rules: %+v", bs)
	}

	// Appendix C's rows in order, each with its class and the number of field phrases it
	// splits into. The class is pinned here because the seam check reads it: a row
	// reclassed in the file would make its table's reads identifier-free.
	rows := []struct {
		row     string
		class   Class
		phrases int
	}{
		{"Member", MemberLinked, 8},
		{"Member credential", MemberLinked, 3},
		{"Host link", MemberLinked, 2},
		{"Record: member turns", MemberLinked, 4},
		{"Course position", MemberLinked, 4},
		{"Consent key", MemberLinked, 2},
		{"Event log", Pseudonymous, 9},
		{"Safety log", Pseudonymous, 7},
		{"Suppression log", Pseudonymous, 4},
		{"Consent record", Pseudonymous, 5},
		{"Operator user", OperatorAndInstance, 6},
		{"Revision", OperatorAndInstance, 9},
		{"Content", OperatorAndInstance, 9},
		{"Configuration", OperatorAndInstance, 12},
		{"Vendor and processor terms", OperatorAndInstance, 7},
		{"Pack overlays", OperatorAndInstance, 5},
		{"Deletion tombstone", OperatorAndInstance, 3},
		{"Keys", OperatorAndInstance, 5},
		{"Schema version", OperatorAndInstance, 3},
	}
	if len(s.Rows) != len(rows) {
		t.Fatalf("%d rows; want %d", len(s.Rows), len(rows))
	}
	for i, want := range rows {
		got := s.Rows[i]
		if got.Row != want.row || got.Class != want.class || len(got.Fields) != want.phrases {
			t.Errorf("row %d is %q (%s) with %d phrases; want %q (%s) with %d", i, got.Row, got.Class, len(got.Fields), want.row, want.class, want.phrases)
		}
	}

	tables := []struct {
		name    string
		columns string
	}{
		{"member", "member_id login_identifier age_band declared_country declared_region region_agreement age_signal_kind pseudonym created_at"},
		{"member_credential", "credential_id member_id public_key backup_eligible"},
		{"host_link", "host_issuer host_member_id member_id"},
		{"member_turn", "member_id session_id words said_at"},
		{"course_position", "member_id course_id completed_unit_ids updated_at"},
		{"consent_key", "consent_pseudonym login_identifier host_issuer host_member_id retention_date"},
		{"event_log", "chain_seq pseudonym session_id event_type modality version prompt_hash pack_hash recorded_at prev_hash chain_hash"},
		{"safety_log", "chain_seq pseudonym event_type classifier_route statement_id served_country served_region recorded_at prev_hash chain_hash"},
		{"suppression_log", "chain_seq pseudonym filter_rule_id recorded_at prev_hash chain_hash"},
		{"consent_record", "chain_seq consent_pseudonym consent_kind version recorded_at prev_hash chain_hash"},
		{"operator_user", "operator_id login_identifier role"},
		{"operator_credential", "credential_id operator_id public_key backup_eligible"},
		{"setup_agent_token", "token_hash operator_id scope expires_at revoked_at revocation_seq"},
		{"revision", "revision_id parent_id author change_kind content_hash checks commit_sha status created_at"},
		{"content_file", "revision_id path body sha256"},
		{"configuration_file", "revision_id path body sha256"},
		{"processor_terms_file", "revision_id path body sha256"},
		{"overlay_file", "revision_id path body sha256"},
		{"deletion_tombstone", "deleted_member_id deleted_at tombstone_seq"},
		{"host_verification_key", "key_id host_issuer public_key created_at retired_at retirement_seq"},
		{"used_launch_token", "host_issuer token_id expires_at"},
		{"sealed_key", "key_id purpose private_key_sealed created_at retired_at retirement_seq"},
		{"statement_key_certificate", "key_id certificate"},
		{"schema_applied", "filename checksum applied_at"},
	}
	if len(s.Tables) != len(tables) {
		t.Fatalf("%d tables; want %d", len(s.Tables), len(tables))
	}
	for i, want := range tables {
		got := s.Tables[i]
		var names []string
		for _, c := range got.Columns {
			names = append(names, c.Name)
		}
		if got.Name != want.name || strings.Join(names, " ") != want.columns {
			t.Errorf("table %d is %s (%s); want %s (%s)", i, got.Name, strings.Join(names, " "), want.name, want.columns)
		}
	}

	want := "member member_credential host_link member_turn course_position consent_key"
	if got := strings.Join(s.MemberLinkedTables(), " "); got != want {
		t.Errorf("the member-linked tables are %s; want %s", got, want)
	}
}
