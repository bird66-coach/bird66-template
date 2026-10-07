// Command testran proves that named tests ran and passed. It reads `go test -json` events
// on standard input:
//
//	go test -json -run '^TestX$' ./pkg | testran TestX TestX/sub
//
// It exits 0 only when every named test passed exactly once, no test was skipped or
// failed, and no package failed. A `go test -run` over no match exits 0, and so does a skipped test; a required
// check that is one test needs this proof that it ran.
//
// It exits 1 naming each test missing, passed more than once, skipped or failed, and each
// package that failed, and 2 on
// input that is empty, unreadable, or holds no event, or on a usage error.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stderr))
}

// event is the part of a test2json event testran reads.
type event struct {
	Action  string
	Package string
	Test    string
}

func run(names []string, in io.Reader, stderr io.Writer) int {
	if len(names) == 0 {
		fmt.Fprintln(stderr, "usage: go test -json … | testran TEST…")
		return 2
	}
	passed := map[string]int{}
	var problems []string
	events := 0
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var e event
		if err := json.Unmarshal(line, &e); err != nil {
			fmt.Fprintf(stderr, "testran: a line is not a go test -json event: %v\n", err)
			return 2
		}
		events++
		if e.Test == "" {
			// A package can fail after its tests passed: its TestMain exits non-zero, it
			// panics at exit, or it does not build.
			if e.Action == "fail" || e.Action == "build-fail" {
				problems = append(problems, "package "+e.Package+" failed")
			}
			continue
		}
		switch e.Action {
		case "pass":
			passed[e.Test]++
		case "skip":
			problems = append(problems, e.Test+" was skipped")
		case "fail":
			problems = append(problems, e.Test+" failed")
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(stderr, "testran: reading the events: %v\n", err)
		return 2
	}
	if events == 0 {
		fmt.Fprintln(stderr, "testran: no go test -json event was read")
		return 2
	}
	for _, n := range names {
		switch c := passed[n]; {
		case c == 0:
			problems = append(problems, n+" did not pass: it did not run, or did not finish")
		case c > 1:
			problems = append(problems, fmt.Sprintf("%s passed %d times; the name ran in more than one package", n, c))
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		for _, p := range problems {
			fmt.Fprintln(stderr, "testran: "+p)
		}
		return 1
	}
	fmt.Fprintf(stderr, "testran: %d named test(s) ran and passed, none skipped\n", len(names))
	return 0
}
