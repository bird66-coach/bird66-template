// Command deploysmoke is the deploy check CI runs (FR-5, FR-6, SM-1; NFR-4). It builds the
// image with plain Docker, runs it against the official Postgres image on a network with no
// route out, and shows the instance migrates, becomes ready, serves the console and reaches
// nothing outside. It then builds the planted image, whose three planted calls (at start,
// per request and on a schedule) must each be caught.
//
// It has four modes:
//
//	deploysmoke run ROOT      the check, from the repository's root; it calls Docker
//	deploysmoke watch ...     the recorder: answers every DNS query with its own address,
//	                          accepts TCP on its ports, and logs every name and connection
//	deploysmoke probe ...     the client: waits for readiness, asks for the console, then
//	                          looks up a canary name and connects to the recorder, so the
//	                          run's log shows the recorder recording
//	deploysmoke counters      prints its network namespace's count of packets sent with no
//	                          route; run in the instance's namespace, it counts every dial
//	                          to an address off the network that no name would show
//
// run starts watch, probe and counters as containers on the check's network, from a copy
// of this binary built for Docker's architecture, so only run needs Docker.
//
// Exit status: 0 when the check passes, 1 when it fails, naming what failed, and 2 when it
// cannot run (no Docker, a usage error).
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

const usage = "usage: deploysmoke run ROOT | deploysmoke watch [flags] | deploysmoke probe [flags] | deploysmoke counters"

// cli dispatches on the mode.
func cli(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	switch args[0] {
	case "run":
		return runCLI(ctx, args[1:], stdout, stderr)
	case "watch":
		return watchCLI(ctx, args[1:], stdout, stderr)
	case "probe":
		return probeCLI(ctx, args[1:], stdout, stderr)
	case "counters":
		return countersCLI(ctx, args[1:], stdout, stderr)
	}
	fmt.Fprintln(stderr, usage)
	return 2
}
