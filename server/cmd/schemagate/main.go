// Command schemagate is the schema gate (FR-85): it migrates a scratch database made on
// DATABASE_URL's server, holds it equal to the schedule beside the migrations, and drops
// the database and its roles. Before it reports it plants each difference it must catch.
//
// It exits 0 when the database is exactly as scheduled and the self-test fired, 1 with one
// line per difference, and 2 when it could not run or a plant did not turn it red.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"mentor.example/server/storage/schema"
	"mentor.example/server/storage/schemagate"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	code := run(ctx)
	stop()
	os.Exit(code)
}

func run(ctx context.Context) int {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		fmt.Println("schemagate: DATABASE_URL is not set")
		return 2
	}
	res, err := schemagate.Run(ctx, schemagate.Options{
		SuperuserURL: url,
		Schedule:     schema.ScheduleFile(),
		Log:          os.Stdout,
	})
	if err != nil {
		fmt.Println(err)
		return 2
	}
	if len(res.Differences) > 0 {
		for _, d := range res.Differences {
			where := d.Table
			if d.Column != "" {
				where += "." + d.Column
			}
			if where == "" {
				fmt.Printf("%s %s\n", d.Kind, d.Detail)
				continue
			}
			fmt.Printf("%s %s %s\n", d.Kind, where, d.Detail)
		}
		fmt.Printf("schemagate: %d differences\n", len(res.Differences))
		return 1
	}
	fmt.Printf("schemagate: %d tables, %d columns as scheduled; self-test passed\n", res.Tables, res.Columns)
	return 0
}
