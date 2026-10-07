package schemagate

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/schedule"
	"mentor.example/server/storage/schema"
)

// scratchState reads whether the run's database and its roles exist.
func scratchState(t *testing.T, url, database, prefix string) (dbExists bool, roleCount int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM pg_database WHERE datname = $1`, database).Scan(&n); err != nil {
		t.Fatalf("read databases: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM pg_roles WHERE starts_with(rolname, $1)`, prefix).Scan(&roleCount); err != nil {
		t.Fatalf("read roles: %v", err)
	}
	return n == 1, roleCount
}

// swap replaces a package seam for one test and restores it when the test ends. A test
// that swaps a seam never runs in parallel.
func swap[T any](t *testing.T, seam *T, v T) {
	t.Helper()
	old := *seam
	*seam = v
	t.Cleanup(func() { *seam = old })
}

// watch records the scratch names the run made.
func watch(t *testing.T) (database, prefix *string) {
	t.Helper()
	var d, p string
	swap(t, &onScratch, func(db, pr string) { d, p = db, pr })
	return &d, &p
}

func TestTheGatePassesOnTheChain(t *testing.T) {
	url := dbtest.Database(t)
	database, prefix := watch(t)
	duringDB, duringRoles := false, 0
	swap(t, &migrateRun, func(ctx context.Context, o migrate.Options) (migrate.Result, error) {
		res, err := migrate.Run(ctx, o)
		duringDB, duringRoles = scratchState(t, url, *database, *prefix)
		return res, err
	})
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	res, err := Run(ctx, Options{SuperuserURL: url, Schedule: schema.ScheduleFile(), Log: io.Discard})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(res.Differences) != 0 {
		t.Errorf("differences on the chain: %+v", res.Differences)
	}
	if res.Tables != 24 || res.Columns != 124 {
		t.Errorf("%d tables, %d columns; want 24, 124", res.Tables, res.Columns)
	}
	if res.Database != *database || res.Prefix != *prefix {
		t.Errorf("the result names %s and %s; the run made %s and %s", res.Database, res.Prefix, *database, *prefix)
	}
	if !duringDB || duringRoles != 6 {
		t.Fatalf("during the run: database %v, %d roles; want the database and six roles (the control)", duringDB, duringRoles)
	}
	if db, n := scratchState(t, url, *database, *prefix); db || n != 0 {
		t.Errorf("after the run: database %v, %d roles remain", db, n)
	}
}

func TestTheSelfTestCatchesAGateThatSeesNothing(t *testing.T) {
	url := dbtest.Database(t)
	database, prefix := watch(t)
	swap(t, &compare, func(schedule.Schedule, Catalogue, string) []Difference { return nil })
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	_, err := Run(ctx, Options{SuperuserURL: url, Schedule: schema.ScheduleFile(), Log: io.Discard})
	if !errors.Is(err, ErrSelfTest) {
		t.Fatalf("Run: %v; want ErrSelfTest", err)
	}
	named := false
	for _, p := range plants {
		named = named || (err != nil && strings.HasSuffix(err.Error(), ": "+p.name))
	}
	if !named {
		t.Errorf("the error names no plant: %v", err)
	}
	if *database == "" {
		t.Fatal("the run made no scratch database")
	}
	if db, n := scratchState(t, url, *database, *prefix); db || n != 0 {
		t.Errorf("after the run: database %v, %d roles remain", db, n)
	}
}

// withScheduledRiskLevel is the real schedule with revision.risk_level mapped to the
// Revision row's status phrase, which no migration creates.
func withScheduledRiskLevel(t *testing.T) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(schema.ScheduleFile(), &doc); err != nil {
		t.Fatal(err)
	}
	for _, x := range doc["tables"].([]any) {
		table := x.(map[string]any)
		if table["name"] == "revision" {
			table["columns"] = append(table["columns"].([]any), map[string]any{
				"name": "risk_level", "type": "text", "not_null": false,
				"fields": []any{"status (draft, publishing, passed, failed)"},
			})
		}
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAScheduleBreachIsADifference(t *testing.T) {
	url := dbtest.Database(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	res, err := Run(ctx, Options{SuperuserURL: url, Schedule: withScheduledRiskLevel(t), Log: io.Discard})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got, want := kinds(res.Differences), set(ScheduleBreach, MissingColumn); got != want {
		t.Fatalf("kinds %s; want %s: %+v", got, want, res.Differences)
	}
	for _, d := range res.Differences {
		if d.Table != "revision" || d.Column != "risk_level" {
			t.Errorf("a difference on another column: %+v", d)
		}
	}
}

func TestAMalformedScheduleStopsTheRun(t *testing.T) {
	url := dbtest.Database(t)
	database, _ := watch(t)
	_, err := Run(context.Background(), Options{SuperuserURL: url, Schedule: []byte(`{"rows":[]}`)})
	if !errors.Is(err, schedule.ErrMalformed) {
		t.Fatalf("Run: %v; want ErrMalformed", err)
	}
	if *database != "" {
		t.Errorf("a scratch database was made: %s", *database)
	}
}

// TestAURLNamingItsDatabaseIsRefused: the driver applies a query key over the path, so
// a URL naming its database in the query would make the gate migrate and plant on that
// database while the scratch one was made and dropped empty.
func TestAURLNamingItsDatabaseIsRefused(t *testing.T) {
	database, _ := watch(t)
	for _, u := range []string{
		"postgres://u@127.0.0.1:1/x?dbname=real",
		"postgres://u@127.0.0.1:1/x?Database=real",
		"POSTGRES://u@127.0.0.1:1/x",
	} {
		_, err := Run(context.Background(), Options{SuperuserURL: u, Schedule: schema.ScheduleFile()})
		if !errors.Is(err, ErrURL) {
			t.Errorf("%s: %v; want ErrURL", u, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Run(ctx, Options{SuperuserURL: "postgres://u@127.0.0.1:1/x", Schedule: schema.ScheduleFile()}); !errors.Is(err, context.Canceled) {
		t.Errorf("a cancelled context: %v; want context.Canceled", err)
	}
	if *database != "" {
		t.Errorf("a scratch database was made: %s", *database)
	}
}

func TestAKeyValueURLIsRefused(t *testing.T) {
	database, _ := watch(t)
	_, err := Run(context.Background(), Options{SuperuserURL: "host=localhost dbname=x", Schedule: schema.ScheduleFile()})
	if !errors.Is(err, ErrURL) {
		t.Fatalf("Run: %v; want ErrURL", err)
	}
	if *database != "" {
		t.Errorf("a scratch database was made: %s", *database)
	}
}

func TestTheCleanupRunsOnFailure(t *testing.T) {
	url := dbtest.Database(t)
	var database, prefix string
	during := false
	swap(t, &onScratch, func(d, p string) {
		database, prefix = d, p
		during, _ = scratchState(t, url, d, p)
	})
	swap(t, &migrateRun, func(context.Context, migrate.Options) (migrate.Result, error) {
		return migrate.Result{}, migrate.ErrLockHeld
	})
	_, err := Run(context.Background(), Options{SuperuserURL: url, Schedule: schema.ScheduleFile(), Log: io.Discard})
	if !errors.Is(err, ErrSetup) || !errors.Is(err, migrate.ErrLockHeld) || !strings.Contains(err.Error(), "lock_held") {
		t.Fatalf("Run: %v; want ErrSetup naming lock_held", err)
	}
	if !during {
		t.Fatal("the database did not exist during the run (the control)")
	}
	if db, n := scratchState(t, url, database, prefix); db || n != 0 {
		t.Errorf("after the run: database %v, %d roles remain", db, n)
	}
}
