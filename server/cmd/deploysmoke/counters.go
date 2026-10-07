package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// noRouteKey names the count the counters mode prints: packets the kernel refused to send
// because the network namespace has no route to their destination. On the check's internal
// network that is every dial to an address off the network, over TCP or UDP, by a bare
// address or a name: the one kind of egress no lookup and no connection would show.
const noRouteKey = "OutNoRoutes"

// countersCLI prints the no-route count of the network namespace it runs in. The check
// runs it in the instance's namespace (--network container:<instance>).
func countersCLI(_ context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: deploysmoke counters")
		return 2
	}
	snmp, err := os.ReadFile("/proc/net/snmp")
	if err != nil {
		fmt.Fprintf(stderr, "counters: %v\n", err)
		return 2
	}
	// Absent where IPv6 is off; then only IPv4 counts.
	snmp6, _ := os.ReadFile("/proc/net/snmp6")
	n, err := noRoutes(string(snmp), string(snmp6))
	if err != nil {
		fmt.Fprintf(stderr, "counters: %v\n", err)
		return 2
	}
	fmt.Fprintf(stdout, "%s %d\n", noRouteKey, n)
	return 0
}

var errCounters = errors.New("counters: the Ip row of /proc/net/snmp has no OutNoRoutes")

// noRoutes sums the IPv4 and IPv6 no-route counters from the two files' contents. The
// first is pairs of lines per protocol, a header of names and a row of values, both
// starting "Ip:"; the second is one "name value" per line, the name prefixed "Ip6".
func noRoutes(snmp, snmp6 string) (uint64, error) {
	lines := strings.Split(snmp, "\n")
	var total uint64
	found := false
	for i := 0; i+1 < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "Ip:") || !strings.HasPrefix(lines[i+1], "Ip:") {
			continue
		}
		names, values := strings.Fields(lines[i])[1:], strings.Fields(lines[i+1])[1:]
		for k, name := range names {
			if name != noRouteKey || k >= len(values) {
				continue
			}
			v, err := strconv.ParseUint(values[k], 10, 64)
			if err != nil {
				return 0, fmt.Errorf("counters: %s is %q", noRouteKey, values[k])
			}
			total += v
			found = true
		}
		break
	}
	if !found {
		return 0, errCounters
	}
	for _, line := range strings.Split(snmp6, "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == "Ip6"+noRouteKey {
			v, err := strconv.ParseUint(f[1], 10, 64)
			if err != nil {
				return 0, fmt.Errorf("counters: Ip6%s is %q", noRouteKey, f[1])
			}
			total += v
		}
	}
	return total, nil
}

// parseCounter reads the counters mode's one line.
func parseCounter(out string) (uint64, error) {
	f := strings.Fields(out)
	if len(f) != 2 || f[0] != noRouteKey {
		return 0, fmt.Errorf("the counters container printed %q, want %q and a number", strings.TrimSpace(out), noRouteKey)
	}
	return strconv.ParseUint(f[1], 10, 64)
}
