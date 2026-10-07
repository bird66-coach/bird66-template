package schema

import (
	"context"
	"testing"

	"mentor.example/server/storage/dbtest"
)

func TestExpectedIsTheHighestEmbeddedName(t *testing.T) {
	if got := Expected(); got != "0004_log_lock_bound_and_verifier.sql" {
		t.Fatalf("Expected() = %q, want 0004_log_lock_bound_and_verifier.sql", got)
	}
	names := chainNames(t)
	if got, want := Expected(), names[len(names)-1]; got != want {
		t.Fatalf("Expected() = %q, but the highest embedded name is %q", got, want)
	}
}

func TestRecordedReadsTheHighestAppliedName(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()

	got, err := Recorded(ctx, db)
	if err != nil || got != "" {
		t.Fatalf("Recorded on a fresh schema = %q, %v; want \"\", nil", got, err)
	}
	if _, err := Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, err = Recorded(ctx, db)
	if err != nil || got != Expected() {
		t.Fatalf("Recorded after Apply = %q, %v; want %q", got, err, Expected())
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO schema_applied (filename, checksum) VALUES ('9999_later.sql', 'planted')`); err != nil {
		t.Fatalf("plant: %v", err)
	}
	got, err = Recorded(ctx, db)
	if err != nil || got != "9999_later.sql" {
		t.Fatalf("Recorded with a planted later row = %q, %v; want 9999_later.sql", got, err)
	}
}
