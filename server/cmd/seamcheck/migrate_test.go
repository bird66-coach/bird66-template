package main

import "testing"

// The migrator runs role, schema and catalogue statements with no member identifier, and
// is held to the schema runner's rule instead: it may not name a member-scope table.
func TestTheMigratorIsHeldToTheSchemaRunnersRule(t *testing.T) {
	lock := func(extra string) string {
		return `package migrate

import "context"

func lock(ctx context.Context, c *Conn) error {
	_, err := c.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", 1)` + extra + `
	return err
}
`
	}
	expect(t, "the lock query in storage/migrate", checkSeamOne, nameMemberID,
		map[string]string{"storage/migrate/migrate.go": lock("")}, 0)
	expect(t, "storage/migrate naming the members table", checkSeamOne, nameMemberID,
		map[string]string{"storage/migrate/migrate.go": lock("\n\t_, err = c.QueryRowContext(ctx, \"SELECT count(*) FROM members\")")}, 1)
}
