package isolationgate

import (
	"testing"

	"mentor.example/server/storage/roles"
)

// TestTheGateNamesTheColumn: the console role's UPDATE on a revision is on two columns, and
// a grant on a third is a finding that says which. A gate that read only whether a role
// holds a privilege on some column of a table would see no difference.
func TestTheGateNamesTheColumn(t *testing.T) {
	db, _, prefix := migrated(t)
	console := quote(roles.Name(prefix, roles.Console))
	if fs := readAfter(t, db, prefix, false); len(fs) > 0 {
		t.Fatalf("the migrated chain, with its two column grants, reads %v", fs)
	}
	fs := readAfter(t, db, prefix, false, `GRANT UPDATE (author) ON revision TO `+console)
	if len(fs) != 1 || !holds(fs, prefix, want{Privilege, string(roles.Console), "column revision.author", "UPDATE", "held, not expected"}) {
		t.Errorf("a grant on the author reads %v, want one finding that names the column", fs)
	}
	fs = readAfter(t, db, prefix, false, `REVOKE UPDATE (commit_sha) ON revision FROM `+console)
	if len(fs) != 1 || !holds(fs, prefix, want{Privilege, string(roles.Console), "column revision.commit_sha", "UPDATE", "expected, not held"}) {
		t.Errorf("a grant taken away reads %v, want one finding that names the column", fs)
	}
	if fs = readAfter(t, db, prefix, false, `GRANT UPDATE ON revision TO `+console); !holds(fs, prefix,
		want{Privilege, string(roles.Console), "table revision", "UPDATE", "held, not expected"}) {
		t.Errorf("a grant on the whole table reads %v", fs)
	}
}
