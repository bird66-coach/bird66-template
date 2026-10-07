package main

import (
	"strings"
	"testing"
)

// canaryLog is what every run's recorder must hold: the probe's lookup and connection.
var canaryLog = "dns " + probeIP + " " + canaryName + "\ntcp " + probeIP + " " + recorderPort + "\n"

func TestTheVerdict(t *testing.T) {
	if err := releaseVerdict(canaryLog, probeIP, 0); err != nil {
		t.Errorf("the canary alone = %v, want nil", err)
	}
	if err := releaseVerdict("\n"+canaryLog+"\n", probeIP, 0); err != nil {
		t.Errorf("the canary with blank lines = %v, want nil", err)
	}

	// Silence, or a recorder that failed, is red in a release.
	for _, c := range []struct{ name, log, want string }{
		{"an empty log", "", "canary lookup was not recorded"},
		{"the canary's lookup missing", "tcp " + probeIP + " " + recorderPort + "\n", "canary lookup was not recorded"},
		{"the canary's connection missing", "dns " + probeIP + " " + canaryName + "\n", "canary connection was not recorded"},
		{"a listener that stopped", canaryLog + "error dns read udp: use of closed network connection\n", "stopped recording"},
		{"a malformed query", canaryLog + "dns 10.213.29.13 " + malformed + "\n", malformed},
	} {
		err := releaseVerdict(c.log, probeIP, 0)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s = %v, want red naming %q", c.name, err, c.want)
		}
	}

	// Anything the instance reaches is red, named with its source.
	for _, c := range []struct{ log, names string }{
		{"dns 10.213.29.13 api.vendor.example\n", "api.vendor.example from 10.213.29.13"},
		{"tcp 10.213.29.13 443\n", "443 from 10.213.29.13"},
		{"something else\n", "something else"},
		{"dns 10.213.29.12 a.example\ndns 10.213.29.12 a.example\ntcp 10.0.0.1 80\n", "a.example from 10.213.29.12"},
		{"dns a.example\n", "dns a.example"}, // the old two-field form is unreadable now
	} {
		err := releaseVerdict(canaryLog+c.log, probeIP, 0)
		if err == nil || !strings.Contains(err.Error(), c.names) {
			t.Errorf("release log %q = %v, want red naming %q", c.log, err, c.names)
		}
	}
	if err := releaseVerdict(canaryLog, probeIP, 2); err == nil || !strings.Contains(err.Error(), "2 packets sent with no route") {
		t.Errorf("a no-route count of 2 = %v, want red naming it", err)
	}

	all := canaryLog +
		"dns " + instanceIP + " start.plant.supplier.test\ndns " + instanceIP + " start.plant.supplier.test\n" +
		"dns " + instanceIP + " request.plant.supplier.test\ndns " + instanceIP + " schedule.plant.supplier.test\n" +
		"tcp " + instanceIP + " 443\ntcp " + instanceIP + " 443\n"
	if err := plantedVerdict(all, instanceIP, probeIP, 1); err != nil {
		t.Errorf("the three plants, duplicated, and one no-route packet = %v, want nil", err)
	}
	for _, missing := range plantedNames {
		log := strings.ReplaceAll(all, "dns "+instanceIP+" "+missing+"\n", "")
		err := plantedVerdict(log, instanceIP, probeIP, 1)
		if err == nil || !strings.Contains(err.Error(), missing) {
			t.Errorf("without %s = %v, want red naming it", missing, err)
		}
	}
	for _, c := range []struct{ name, log, want string }{
		{"an extra name", all + "dns " + instanceIP + " relay.smoke.test\n", "relay.smoke.test"},
		{"a plant looked up by the migrator", all + "dns 10.213.29.12 start.plant.supplier.test\n", "from 10.213.29.12, which is not a plant"},
		{"a connection from the migrator", all + "tcp 10.213.29.12 443\n", "10.213.29.12, which is not the instance"},
		{"an unreadable line", all + "garbage\n", "unreadable"},
		{"the canary missing", strings.Replace(all, canaryLog, "", 1), "canary lookup was not recorded"},
		{"no planted connection", strings.ReplaceAll(all, "tcp "+instanceIP+" 443\n", ""), "no planted connection reached the recorder"},
		{"a listener that stopped", all + "error tcp accept: closed\n", "stopped recording"},
	} {
		err := plantedVerdict(c.log, instanceIP, probeIP, 1)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s = %v, want red naming %q", c.name, err, c.want)
		}
	}
	if err := plantedVerdict(all, instanceIP, probeIP, 0); err == nil || !strings.Contains(err.Error(), "bare-address dial was not counted") {
		t.Errorf("a no-route count of 0 in the planted run = %v, want red naming it", err)
	}
}

func TestTheReleaseBinaryHasNoPlant(t *testing.T) {
	if holdsPlant([]byte("\x7fELF...net/http...mentor.example/server...")) {
		t.Error("a clean binary reads as holding a plant")
	}
	if !holdsPlant([]byte("\x7fELF...start.plant.supplier.test:443...")) {
		t.Error("a planted binary reads as clean")
	}
}
