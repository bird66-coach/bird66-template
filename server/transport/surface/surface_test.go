package surface

import (
	"net/http/httptest"
	"testing"
)

func TestHostMatches(t *testing.T) {
	if HostMatches("localhost:80", "localhost", "http://localhost") != true || HostMatches("localhost:443", "localhost", "http://localhost") {
		t.Error("HostMatches does not read the origin's scheme for the default port")
	}
}

func TestClientIP(t *testing.T) {
	const header = "X-Real-IP"
	for _, c := range []struct {
		label, header, remote string
		given                 []string
		want                  string
	}{
		{"the variable unset, the header ignored", "", "192.0.2.1:4000", []string{"198.51.100.7"}, "192.0.2.1"},
		{"the header set", header, "192.0.2.1:4000", []string{" 198.51.100.7 "}, "198.51.100.7"},
		{"the header absent", header, "192.0.2.1:4000", nil, "192.0.2.1"},
		{"a list", header, "192.0.2.1:4000", []string{"198.51.100.7, 198.51.100.8"}, "192.0.2.1"},
		{"the header twice", header, "192.0.2.1:4000", []string{"198.51.100.7", "198.51.100.8"}, "192.0.2.1"},
		{"not an address", header, "192.0.2.1:4000", []string{"example.test"}, "192.0.2.1"},
		{"an address with its port", header, "192.0.2.1:4000", []string{"198.51.100.7:4000"}, "192.0.2.1"},
		{"an IPv6 address by its first 64 bits", header, "192.0.2.1:4000", []string{"2001:db8:1:2:3:4:5:6"}, "2001:db8:1:2::/64"},
		{"another of the same 64 bits", header, "192.0.2.1:4000", []string{"2001:db8:1:2:ffff::1"}, "2001:db8:1:2::/64"},
		{"an IPv6 connection", "", "[2001:db8:1:3::9]:4000", nil, "2001:db8:1:3::/64"},
		{"an IPv6 connection with a zone", "", "[fe80::1%en0]:4000", nil, "fe80::/64"},
		{"an IPv4 address in IPv6's form", "", "[::ffff:192.0.2.1]:4000", nil, "192.0.2.1"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		for _, v := range c.given {
			r.Header.Add(header, v)
		}
		if got := ClientIP(r, c.header); got != c.want {
			t.Errorf("%s: %q, want %q", c.label, got, c.want)
		}
	}
}
