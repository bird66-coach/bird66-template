package isolationgate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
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

func run(t *testing.T, url string) (Result, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	return Run(ctx, Options{SuperuserURL: url, Schedule: schema.ScheduleFile(), Log: io.Discard})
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
	res, err := run(t, url)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("findings on the chain: %v", res.Findings)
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
	swap(t, &compare, func(Catalogue, Matrix) []Finding { return nil })
	_, err := run(t, url)
	if !errors.Is(err, ErrSelfTest) {
		t.Fatalf("Run: %v; want ErrSelfTest", err)
	}
	if !strings.HasSuffix(err.Error(), ": "+plants[0].name) {
		t.Errorf("the error does not name the first plant: %v", err)
	}
	if db, n := scratchState(t, url, *database, *prefix); db || n != 0 {
		t.Errorf("after the run: database %v, %d roles remain", db, n)
	}
}

// TestTheSelfTestCatchesAGateBlindToAPlant blinds the comparison to one plant's finding
// at a time: the run must stop at that plant and name it, so no plant is skipped.
func TestTheSelfTestCatchesAGateBlindToAPlant(t *testing.T) {
	for _, p := range plants {
		t.Run(p.name, func(t *testing.T) {
			url := dbtest.Database(t)
			database, prefix := watch(t)
			swap(t, &compare, func(cat Catalogue, want Matrix) []Finding {
				var out []Finding
				for _, f := range Compare(cat, want) {
					if f.Kind == p.kind && f.Object == p.object {
						continue
					}
					out = append(out, f)
				}
				return out
			})
			_, err := run(t, url)
			if !errors.Is(err, ErrSelfTest) {
				t.Fatalf("Run: %v; want ErrSelfTest", err)
			}
			if !strings.HasSuffix(err.Error(), ": "+p.name) {
				t.Errorf("the error does not name the plant %q: %v", p.name, err)
			}
			if db, n := scratchState(t, url, *database, *prefix); db || n != 0 {
				t.Errorf("after the run: database %v, %d roles remain", db, n)
			}
		})
	}
}

// TestTheChainStepCatchesARefusalThatRefusesNothing: the catalogue cannot show what a
// trigger's function does. With log_refuse replaced by a body that raises nothing, the
// chain step fails.
func TestTheChainStepCatchesARefusalThatRefusesNothing(t *testing.T) {
	db, _, prefix := migrated(t)
	ctx := context.Background()
	if err := chainOnce(ctx, db, prefix); err != nil {
		t.Fatalf("chainOnce on the migrated chain = %v, want nil (the control)", err)
	}
	tx := begin(t, db, roles.Name(prefix, roles.Owner))
	mustExec(t, tx, `CREATE OR REPLACE FUNCTION log_refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$`)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := chainOnce(ctx, db, prefix); !errors.Is(err, ErrSelfTest) || !strings.Contains(err.Error(), "did not refuse") {
		t.Errorf("chainOnce with a refusal that refuses nothing = %v, want ErrSelfTest naming the refusal", err)
	}
}

func roleFindings(fs []Finding) []Finding {
	var out []Finding
	for _, f := range fs {
		if f.Kind == Role {
			out = append(out, f)
		}
	}
	return out
}

// TestARoleTheChainMakesIsAFinding: a role under the run's own prefix beyond its six is
// one the chain made, and the cleanup drops it with the six.
func TestARoleTheChainMakesIsAFinding(t *testing.T) {
	url := dbtest.Database(t)
	database, prefix := watch(t)
	swap(t, &migrateRun, func(ctx context.Context, o migrate.Options) (migrate.Result, error) {
		res, err := migrate.Run(ctx, o)
		if err != nil {
			return res, err
		}
		db, err := sql.Open("pgx", o.SuperuserURL)
		if err != nil {
			return res, err
		}
		defer db.Close()
		_, err = db.ExecContext(ctx, `CREATE ROLE `+quote(o.Prefix+"stray")+` NOLOGIN`)
		return res, err
	})
	res, err := run(t, url)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := roleFindings(res.Findings)
	if len(got) != 1 || got[0].Role != *prefix+"stray" {
		t.Errorf("role findings %v; want one naming %sstray", got, *prefix)
	}
	if db, n := scratchState(t, url, *database, *prefix); db || n != 0 {
		t.Errorf("after the run: database %v, %d roles remain", db, n)
	}
}

// TestASuperuserRoleIsAFindingWhateverItsName: the role is made in a transaction on the
// run's own connection, read through the real query and rolled back, so it is never
// committed and no concurrent gate sees it.
func TestASuperuserRoleIsAFindingWhateverItsName(t *testing.T) {
	url := dbtest.Database(t)
	name := fmt.Sprintf("t0_0_%d", time.Now().UnixNano())
	swap(t, &rolesAfter, func(ctx context.Context, conn *sql.Conn) ([]roleRow, error) {
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		defer func() { _ = tx.Rollback() }()
		if _, err := tx.ExecContext(ctx, `CREATE ROLE `+quote(name)+` SUPERUSER NOLOGIN`); err != nil {
			return nil, err
		}
		return readRoles(ctx, tx)
	})
	res, err := run(t, url)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := roleFindings(res.Findings)
	if len(got) != 1 || got[0].Role != name {
		t.Errorf("role findings %v; want one naming %s", got, name)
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

func TestAURLNamingItsDatabaseIsRefused(t *testing.T) {
	database, _ := watch(t)
	for _, u := range []string{
		"postgres://u@127.0.0.1:1/x?dbname=real",
		"postgres://u@127.0.0.1:1/x?Database=real",
		"POSTGRES://u@127.0.0.1:1/x",
		"host=localhost dbname=x",
	} {
		_, err := Run(context.Background(), Options{SuperuserURL: u, Schedule: schema.ScheduleFile()})
		if !errors.Is(err, ErrURL) {
			t.Errorf("%s: %v; want ErrURL", u, err)
		}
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
	// A migrator that runs, and so makes its six roles, and then fails.
	madeRoles := 0
	swap(t, &migrateRun, func(ctx context.Context, o migrate.Options) (migrate.Result, error) {
		if _, err := migrate.Run(ctx, o); err != nil {
			return migrate.Result{}, err
		}
		_, madeRoles = scratchState(t, url, database, prefix)
		return migrate.Result{}, migrate.ErrForeignObject
	})
	_, err := run(t, url)
	if !errors.Is(err, ErrSetup) || !errors.Is(err, migrate.ErrForeignObject) || !strings.Contains(err.Error(), "foreign_object") {
		t.Fatalf("Run: %v; want ErrSetup naming foreign_object", err)
	}
	if !during || madeRoles != 6 {
		t.Fatalf("during the run: database %v, %d roles; want the database and six roles (the control)", during, madeRoles)
	}
	if db, n := scratchState(t, url, database, prefix); db || n != 0 {
		t.Errorf("after the run: database %v, %d roles remain", db, n)
	}
}
