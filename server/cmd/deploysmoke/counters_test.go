package main

import (
	"strings"
	"testing"
)

// The two files as a Linux kernel prints them, cut to the rows that matter.
const (
	snmpFixture = "Ip: Forwarding DefaultTTL InReceives InHdrErrors InAddrErrors ForwDatagrams InUnknownProtos InDiscards InDelivers OutRequests OutDiscards OutNoRoutes ReasmTimeout\n" +
		"Ip: 1 64 120 0 0 0 0 0 120 98 0 3 0\n" +
		"Icmp: InMsgs InErrors OutNoRoutes\n" +
		"Icmp: 0 0 7\n" +
		"Tcp: RtoAlgorithm RtoMin\n" +
		"Tcp: 1 200\n"
	snmp6Fixture = "Ip6InReceives                   	0\nIp6OutNoRoutes                  	2\nIp6OutRequests                  	0\n"
)

func TestTheCounters(t *testing.T) {
	n, err := noRoutes(snmpFixture, snmp6Fixture)
	if err != nil || n != 5 {
		t.Errorf("noRoutes = %d, %v, want 5 (3 over IPv4 and 2 over IPv6; Icmp's column is not Ip's)", n, err)
	}
	if n, err := noRoutes(snmpFixture, ""); err != nil || n != 3 {
		t.Errorf("without snmp6 = %d, %v, want 3", n, err)
	}
	if _, err := noRoutes(strings.ReplaceAll(snmpFixture, "OutNoRoutes", "OutSomething"), ""); err == nil {
		t.Error("an Ip row without OutNoRoutes was read")
	}
	if _, err := noRoutes("", ""); err == nil {
		t.Error("an empty file was read")
	}
	if _, err := noRoutes(strings.Replace(snmpFixture, " 3 0\n", " x 0\n", 1), ""); err == nil {
		t.Error("a value that is not a number was read")
	}

	if n, err := parseCounter("OutNoRoutes 4\n"); err != nil || n != 4 {
		t.Errorf("parseCounter = %d, %v, want 4", n, err)
	}
	for _, bad := range []string{"", "OutNoRoutes\n", "Other 4\n", "OutNoRoutes 4 5\n", "OutNoRoutes x\n"} {
		if _, err := parseCounter(bad); err == nil {
			t.Errorf("parseCounter(%q) read a count", bad)
		}
	}
}
