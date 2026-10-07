package dbtest

import (
	"context"
	"database/sql"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestOpenWithURLSharesOneSchema(t *testing.T) {
	db, url := OpenWithURL(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := db.ExecContext(ctx, `CREATE TABLE seen_from_the_url (x int)`); err != nil {
		t.Fatalf("create: %v", err)
	}
	other, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer other.Close()
	var name sql.NullString
	if err := other.QueryRowContext(ctx, `SELECT to_regclass('seen_from_the_url')::text`).Scan(&name); err != nil {
		t.Fatalf("read: %v", err)
	}
	if !name.Valid {
		t.Fatal("a table made through the handle is not visible through the URL")
	}
}

func TestARolePrefixLeavesNoRole(t *testing.T) {
	var prefix string
	t.Run("make", func(t *testing.T) {
		db := Open(t)
		prefix = RolePrefix(t)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		role := prefix + "owner"
		schema := prefix + "schema"
		for _, stmt := range []string{
			`CREATE ROLE "` + role + `" NOLOGIN`,
			`CREATE SCHEMA "` + schema + `" AUTHORIZATION "` + role + `"`,
			// An object the superuser owns, in a schema the role owns: a plain
			// DROP OWNED BY would refuse it, and the role would outlive the test.
			`CREATE TABLE "` + schema + `".held_by_another (x int)`,
		} {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				t.Fatalf("%s: %v", stmt, err)
			}
		}
	})
	db := Open(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var left int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM pg_roles WHERE starts_with(rolname, $1)`, prefix).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Errorf("%d roles under the prefix outlived the test", left)
	}
}

func TestTheBaseURLCarriesNoCredentials(t *testing.T) {
	u := BaseURL(t)
	if strings.Contains(u, "@") || strings.Contains(u, "options") {
		t.Error("the base URL carries user information or options")
	}
}

func TestThePasswordVerdict(t *testing.T) {
	cases := []struct {
		refused, required bool
		want              verdict
	}{
		{true, false, run},
		{true, true, run},
		{false, true, fail},
		{false, false, skip},
	}
	for _, c := range cases {
		if got := decide(c.refused, c.required); got != c.want {
			t.Errorf("decide(%v, %v) = %s, want %s", c.refused, c.required, got, c.want)
		}
	}
}

func TestADatabaseIsMadeAndDropped(t *testing.T) {
	base := baseURL(t)
	exists := func(name string) bool {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		db, err := sql.Open("pgx", base)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer db.Close()
		var n int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM pg_database WHERE datname = $1`, name).Scan(&n); err != nil {
			t.Fatalf("read: %v", err)
		}
		return n == 1
	}
	var name string
	t.Run("make", func(t *testing.T) {
		u, err := url.Parse(Database(t))
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		name = strings.TrimPrefix(u.Path, "/")
		if !exists(name) {
			t.Fatalf("the database %s does not exist during the test", name)
		}
	})
	if name == "" || exists(name) {
		t.Fatalf("the database %q remains after its cleanup", name)
	}
}

func TestBaseURLRefusesAKeyItWouldDrop(t *testing.T) {
	if _, err := stripURL("postgres://u@localhost:5432/d?host=/tmp"); err == nil || !strings.Contains(err.Error(), "host") {
		t.Errorf("a host key: %v; want a refusal naming host", err)
	}
	got, err := stripURL("postgres://u:p@localhost:5432/d?sslmode=disable")
	if err != nil || got != "postgres://localhost:5432/d?sslmode=disable" {
		t.Errorf("sslmode alone: %q, %v", got, err)
	}
	// url.Values skips a segment holding a semicolon; the refusal must not.
	if _, err := stripURL("postgres://u@localhost:5432/d?host=/tmp;sslmode=disable"); err == nil {
		t.Error("a query that does not parse was not refused")
	}
}

func TestAScratchURLRefusesADatabaseKey(t *testing.T) {
	for _, q := range []string{"dbname=real", "Database=real"} {
		if _, err := scratchURL("postgres://u@localhost:5432/d?"+q, "t1"); err == nil || !strings.Contains(err.Error(), strings.SplitN(q, "=", 2)[0]) {
			t.Errorf("%s: %v; want a refusal naming the key", q, err)
		}
	}
	got, err := scratchURL("postgres://u@localhost:5432/d?sslmode=disable", "t1")
	if err != nil || got != "postgres://u@localhost:5432/t1?sslmode=disable" {
		t.Errorf("sslmode alone: %q, %v", got, err)
	}
}
