// Command isolationgate is the isolation gate (FR-84): it migrates a scratch database made
// on DATABASE_URL's server, holds its roles to exactly the grants the gate expects and
// its four logs to append-only, chained and bounded, and drops the database and its
// roles. Before it reports it plants each finding it must catch and exercises the chain.
//
// It exits 0 when the grants and logs are as expected and the self-test fired, 1 with one
// line per finding, and 2 when it could not run or a plant did not turn it red.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"mentor.example/server/storage/isolationgate"
	"mentor.example/server/storage/schema"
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
		fmt.Println("isolationgate: DATABASE_URL is not set")
		return 2
	}
	res, err := isolationgate.Run(ctx, isolationgate.Options{
		SuperuserURL: url,
		Schedule:     schema.ScheduleFile(),
		Log:          os.Stdout,
	})
	if err != nil {
		fmt.Println(err)
		return 2
	}
	if len(res.Findings) > 0 {
		for _, f := range res.Findings {
			fmt.Println(f)
		}
		fmt.Printf("isolationgate: %d findings\n", len(res.Findings))
		return 1
	}
	fmt.Println("isolationgate: grants as expected; four logs append-only and chained; self-test passed")
	return 0
}
