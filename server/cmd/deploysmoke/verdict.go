package main

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

// The three planted calls' hosts. plant_egress.go in cmd/instance dials each; a release
// binary holds none, and its bytes are checked for plantMark.
var plantedNames = []string{
	"request.plant.supplier.test",
	"schedule.plant.supplier.test",
	"start.plant.supplier.test",
}

const plantMark = "plant.supplier.test"

// canaryName is the name the probe looks up at the end of its run, and recorderPort the
// port it then connects to. Both must appear in every run's log, from the probe's address:
// a recorder that has stopped answering or accepting leaves a log that is silent, and
// silence proves nothing until the instrument is shown recording in the same run.
const (
	canaryName   = "canary.probe.smoke.test"
	recorderPort = "443"
)

// observed is a recorder log reduced to its distinct lookups and its distinct connections:
// one lookup makes two queries, and the request plant fires on every request. A lookup is
// "FROM NAME" and a connection "FROM PORT".
type observed struct {
	names       []string
	connections []string
	errors      []string // a listener that stopped: the log is incomplete
	unreadable  []string
}

func reduce(log string) observed {
	var o observed
	for _, line := range strings.Split(log, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		kind, rest, _ := strings.Cut(line, " ")
		fields := strings.Fields(rest)
		switch {
		case kind == dnsLine && len(fields) == 2:
			o.names = appendNew(o.names, fields[0]+" "+fields[1])
		case kind == tcpLine && len(fields) == 2:
			o.connections = appendNew(o.connections, fields[0]+" "+fields[1])
		case kind == errorLine && len(fields) >= 2:
			o.errors = appendNew(o.errors, strings.Join(fields, " "))
		default:
			o.unreadable = appendNew(o.unreadable, line)
		}
	}
	slices.Sort(o.names)
	slices.Sort(o.connections)
	return o
}

func appendNew(list []string, s string) []string {
	if slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// describe turns "FROM NAME" into prose.
func describe(entry string) string {
	from, what, _ := strings.Cut(entry, " ")
	return what + " from " + from
}

// instrument lists what is wrong with the recorder itself: the probe's canary lookup and
// connection missing (the recorder was not recording), a listener that stopped, or a line
// that cannot be read. Each is red in both runs.
func instrument(o observed, probeIP string) []string {
	var bad []string
	if !slices.Contains(o.names, probeIP+" "+canaryName) {
		bad = append(bad, "the probe's canary lookup was not recorded: the recorder was not answering names")
	}
	if !slices.Contains(o.connections, probeIP+" "+recorderPort) {
		bad = append(bad, "the probe's canary connection was not recorded: the recorder was not accepting on "+recorderPort)
	}
	for _, e := range o.errors {
		bad = append(bad, "the recorder stopped recording: "+e)
	}
	for _, u := range o.unreadable {
		bad = append(bad, fmt.Sprintf("an unreadable record %q", u))
	}
	return bad
}

// canary reports whether an entry is the probe's own lookup or connection.
func canary(entry, probeIP string) bool {
	return entry == probeIP+" "+canaryName || entry == probeIP+" "+recorderPort
}

// releaseVerdict is nil when the recorder saw nothing but the probe's canary and no packet
// left the instance without a route; otherwise it names every entry. It does not read the
// supplier list: every name is red, the model vendor's and the relay's included, since a
// blank instance calls none of them unasked. noRoute is the instance's count of packets
// sent to an address the network has no route to: a dial to a bare address, over TCP or
// UDP, which no name and no connection would show.
func releaseVerdict(log, probeIP string, noRoute uint64) error {
	o := reduce(log)
	bad := instrument(o, probeIP)
	for _, n := range o.names {
		if !canary(n, probeIP) {
			bad = append(bad, "looked up "+describe(n))
		}
	}
	for _, c := range o.connections {
		if !canary(c, probeIP) {
			bad = append(bad, "connected to port "+describe(c))
		}
	}
	if noRoute > 0 {
		bad = append(bad, fmt.Sprintf("%d packets sent with no route: a dial to an address off the network", noRoute))
	}
	if len(bad) > 0 {
		return fmt.Errorf("the release reached outside, or the recorder failed: %s", strings.Join(bad, "; "))
	}
	return nil
}

// plantedVerdict is nil when the names are exactly the probe's canary and the three plants
// from the instance's address, every connection is the canary's or the instance's with at
// least one on the recorder's port, and the instance's bare-address dial was counted;
// otherwise it names each missing or extra entry.
func plantedVerdict(log, instanceIP, probeIP string, noRoute uint64) error {
	o := reduce(log)
	bad := instrument(o, probeIP)
	for _, want := range plantedNames {
		if !slices.Contains(o.names, instanceIP+" "+want) {
			bad = append(bad, "the planted call to "+want+" was not caught")
		}
	}
	for _, n := range o.names {
		from, name, _ := strings.Cut(n, " ")
		if !canary(n, probeIP) && (from != instanceIP || !slices.Contains(plantedNames, name)) {
			bad = append(bad, "looked up "+describe(n)+", which is not a plant")
		}
	}
	connected := false
	for _, c := range o.connections {
		from, port, _ := strings.Cut(c, " ")
		switch {
		case canary(c, probeIP):
		case from != instanceIP:
			bad = append(bad, "connected to port "+describe(c)+", which is not the instance")
		case port == recorderPort:
			connected = true
		}
	}
	if !connected {
		bad = append(bad, "no planted connection reached the recorder's port "+recorderPort+": the connection half of the check was not shown")
	}
	if noRoute == 0 {
		bad = append(bad, "the planted bare-address dial was not counted: the no-route count was not shown to work")
	}
	if len(bad) > 0 {
		return fmt.Errorf("the planted run: %s", strings.Join(bad, "; "))
	}
	return nil
}

// holdsPlant reports whether a binary's bytes name a planted host.
func holdsPlant(binary []byte) bool {
	return bytes.Contains(binary, []byte(plantMark))
}
