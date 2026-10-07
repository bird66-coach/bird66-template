package main

import "testing"

// The lifetime connection runs its lock query with no member identifier, and is held to
// the schema runner's rule instead: it may not name a member-scope table.
func TestTheLifetimeConnectionIsHeldToTheSchemaRunnersRule(t *testing.T) {
	lock := func(pkg, extra string) string {
		return "package " + pkg + `

import "context"

func take(ctx context.Context, c *Conn) error {
	_, err := c.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", 1)` + extra + `
	return err
}
`
	}
	expect(t, "the lock query in storage/lifetime", checkSeamOne, nameMemberID,
		map[string]string{"storage/lifetime/lifetime.go": lock("lifetime", "")}, 0)
	expect(t, "storage/lifetime naming the members table", checkSeamOne, nameMemberID,
		map[string]string{"storage/lifetime/lifetime.go": lock("lifetime", "\n\t_, err = c.QueryRowContext(ctx, \"SELECT count(*) FROM members\")")}, 1)
	expect(t, "the lock query in another storage package", checkSeamOne, nameMemberID,
		map[string]string{"storage/other/other.go": lock("other", "")}, 1)
}
