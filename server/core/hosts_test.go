package core

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// examplePlatform is a complete platform whose client identifier is one letter over and over.
func examplePlatform(letter string) OIDCClient {
	return OIDCClient{
		ClientID: strings.Repeat(letter, 26), DisplayName: "Oakfield Community",
		SecretSHA256: strings.Repeat("0f", 32), RedirectURIs: []string{"https://members.example.com/return"},
	}
}

func TestAnAddressIsHeldToItsForm(t *testing.T) {
	long := "https://a.example/" + strings.Repeat("p", 512-len("https://a.example/"))
	for _, c := range []struct {
		uri          string
		https, local error // as an address where only https is taken, and where http is too
	}{
		{"https://a.example", nil, nil},
		{"https://a.example/", nil, nil},
		{"https://A.Example:8443/back?x=1&y=%20", nil, nil},
		{"https://a.example?x=1", nil, nil},
		{long, nil, nil},
		{long + "p", FaultTooLong, FaultTooLong},
		{"http://localhost:8080/back", FaultNotAnAddress, nil},
		{"http://app.localhost/back", FaultNotAnAddress, nil},
		{"https://app.localhost/back", nil, nil},
	} {
		for local, want := range map[bool]error{false: c.https, true: c.local} {
			if got := Address(c.uri, local); got != want {
				t.Errorf("Address(%.40q, %v) = %v, want %v", c.uri, local, got, want)
			}
		}
	}
	for _, uri := range []string{
		"", "a.example/back", "//a.example/back", "https:/a.example", "https://", "https:///back", "https://localhost/back",
		"https://com/back", "http://a.example/back", "http://localhost.example/back", "http://notlocalhost/back", "http://.localhost/back",
		"HTTPS://a.example/back", "ftp://a.example/", "javascript://a.example/%0aalert(1)", "com.example.app://back",
		"https://user@a.example/", "https://user:pass@a.example/", "https://a.example:443@b.example/", `https://a.example\@b.example/`,
		"https://a.example/back#part", "https://a.example/*", "https://*.a.example/", "https://a.example/ back", " https://a.example/",
		"https://a.example/\n", "https://a.example/\u00e9", "https://\u0430.example/", "https://a.example/<b>", `https://a.example/"`,
		"https://a.example/{x}", "https://a.example/a|b", "https://a.example/a^b", "https://a.example/a`b",
		"https://a.example:/", "https://a.example:0/", "https://a.example:65536/", "https://a.example:+80/", "https://a.example:080/", "https://a.example:80:80/",
		"https://192.0.2.7/", "https://[2001:db8::1]/", "https://a.example./", "https://a..example/", "https://-a.example/", "https://a_b.example/",
	} {
		if got := Address(uri, true); got != FaultNotAnAddress {
			t.Errorf("Address(%q) = %v, want %v", uri, got, FaultNotAnAddress)
		}
	}
	if got := IssuerAddress("https://a.example/realm/", false); got != nil {
		t.Errorf("an issuer with a path: %v", got)
	}
	for _, uri := range []string{"https://a.example/?x=1", "https://a.example?"} {
		if got := IssuerAddress(uri, false); got != FaultNotAnAddress {
			t.Errorf("IssuerAddress(%q) = %v", uri, got)
		}
	}
	for uri, want := range map[string]string{"https://A.Example:8443/b?c=d.example": "a.example", "https://a.example?x=/y": "a.example", "http://app.localhost:1/": "app.localhost"} {
		if got := AddressHost(uri); got != want {
			t.Errorf("AddressHost(%q) = %q, want %q", uri, got, want)
		}
	}
	for text, want := range map[string]error{
		"a": nil, strings.Repeat("a", 255): nil, "~!\"#": nil,
		"": FaultNotAClientID, "a b": FaultNotAClientID, "a\x7f": FaultNotAClientID, "\u00e9": FaultNotAClientID, strings.Repeat("a", 256): FaultTooLong,
	} {
		if got := ProviderClientID(text); got != want {
			t.Errorf("ProviderClientID(%.20q) = %v, want %v", text, got, want)
		}
	}
}

func TestAPlatformsFaultIsNamed(t *testing.T) {
	addresses := func(n int) (out []string) {
		for i := range n {
			out = append(out, fmt.Sprintf("https://a.example/%d", i))
		}
		return out
	}
	for name, c := range map[string]struct {
		set   func(*OIDCClient)
		part  string
		row   int
		fault error
	}{
		"as it is":      {func(*OIDCClient) {}, "", 0, nil},
		"no name":       {func(c *OIDCClient) { c.DisplayName = "" }, PartDisplayName, 0, FaultNoName},
		"marks alone":   {func(c *OIDCClient) { c.DisplayName = "-- --" }, PartDisplayName, 0, FaultNoName},
		"80 characters": {func(c *OIDCClient) { c.DisplayName = strings.Repeat("\u00e9", 80) }, "", 0, nil},
		"81 characters": {func(c *OIDCClient) { c.DisplayName = strings.Repeat("a", 81) }, PartDisplayName, 0, FaultTooLong},
		"no address":    {func(c *OIDCClient) { c.RedirectURIs = nil }, PartRedirectURIs, 0, FaultNoAddresses},
		"ten":           {func(c *OIDCClient) { c.RedirectURIs = addresses(10) }, "", 0, nil},
		"eleven":        {func(c *OIDCClient) { c.RedirectURIs = addresses(11) }, PartRedirectURIs, 0, FaultTooManyAddresses},
		"the third bad": {func(c *OIDCClient) { c.RedirectURIs = append(addresses(2), "x") }, PartRedirectURIs, 3, FaultNotAnAddress},
		"one twice":     {func(c *OIDCClient) { c.RedirectURIs = append(addresses(2), addresses(1)...) }, PartRedirectURIs, 3, FaultDuplicateAddress},
	} {
		p := examplePlatform("a")
		c.set(&p)
		if part, row, fault := p.Fault(false); part != c.part || row != c.row || fault != c.fault {
			t.Errorf("%s: %q, %d, %v; want %q, %d, %v", name, part, row, fault, c.part, c.row, c.fault)
		}
	}
	p := examplePlatform("a")
	p.RedirectURIs = []string{"https://b.example/1", "https://A.example/2", "https://b.example:444/3"}
	want := []Party{{Role: RoleOIDCClient, Host: "b.example"}, {Role: RoleOIDCClient, Host: "a.example"}}
	if got := p.Parties(); !reflect.DeepEqual(got, want) {
		t.Errorf("its parties are %+v, want %+v", got, want)
	}
	if got := (Federation{Issuer: "https://Login.example:8443/x"}).Party(); got != (Party{Role: RoleIdentityProvider, Host: "login.example"}) {
		t.Errorf("the provider's party is %+v", got)
	}
}

const clientsPinned = `{
  "clients": [
    {
      "client_id": "aaaaaaaaaaaaaaaaaaaaaaaaaa",
      "display_name": "Oakfield Community",
      "secret_sha256": "0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f",
      "redirect_uris": [
        "https://members.example.com/return?a=1&b=2"
      ]
    },
    {
      "client_id": "bbbbbbbbbbbbbbbbbbbbbbbbbb",
      "display_name": "Oakfield Community",
      "secret_sha256": "0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f",
      "redirect_uris": [
        "https://members.example.com/return"
      ]
    }
  ]
}
`

const federationPinned = `{
  "issuer": "https://login.example/realm",
  "client_id": "mentor"
}
`

func TestThePlatformsFormIsPinned(t *testing.T) {
	a, b := examplePlatform("a"), examplePlatform("b")
	a.RedirectURIs = []string{"https://members.example.com/return?a=1&b=2"}
	given := []OIDCClient{b, a}
	got, err := Canonical(KindOIDCClients, given)
	if err != nil || string(got) != clientsPinned {
		t.Fatalf("the stored form is\n%s\n%v; want\n%s", got, err, clientsPinned)
	}
	if given[0].ClientID != b.ClientID {
		t.Error("the caller's list was put in order")
	}
	if back, err := SnapshotOIDCClients(map[string][]byte{PathOIDCClients: got}); err != nil || !reflect.DeepEqual(back, []OIDCClient{a, b}) {
		t.Errorf("it reads back as %+v, %v", back, err)
	}
	if back, err := SnapshotOIDCClients(nil); err != nil || back != nil {
		t.Errorf("a snapshot with no file: %+v, %v", back, err)
	}
	swap := func(old, with string) string {
		t.Helper()
		if !strings.Contains(clientsPinned, old) {
			t.Fatalf("the pinned form does not hold %q", old)
		}
		return strings.Replace(clientsPinned, old, with, 1)
	}
	for name, body := range map[string]string{
		"no file at all":      "",
		"an empty list":       "{\n  \"clients\": []\n}\n",
		"no list":             "{\n  \"clients\": null\n}\n",
		"no key":              "{}\n",
		"an unknown key":      swap(`"display_name": "Oakfield Community",`, `"display_name": "Oakfield Community", "secret": "x",`),
		"a missing key":       swap("      \"display_name\": \"Oakfield Community\",\n", ""),
		"a repeated key":      swap(`"display_name": "Oakfield Community",`, `"display_name": "Oakfield Community", "display_name": "Oakfield Community",`),
		"unsorted":            swap(strings.Repeat("a", 26), strings.Repeat("c", 26)),
		"one identifier":      swap(strings.Repeat("a", 26), strings.Repeat("b", 26)),
		"a short identifier":  swap(strings.Repeat("a", 26), strings.Repeat("a", 25)),
		"a capital in it":     swap(strings.Repeat("a", 26), "A"+strings.Repeat("a", 25)),
		"a secret, no hash":   swap(strings.Repeat("0f", 32), strings.Repeat("Z", 43)),
		"a hash in capitals":  swap(strings.Repeat("0f", 32), strings.Repeat("0F", 32)),
		"no address":          swap("[\n        \"https://members.example.com/return?a=1&b=2\"\n      ]", "[]"),
		"a null for the list": swap("[\n        \"https://members.example.com/return?a=1&b=2\"\n      ]", "null"),
		"an address in http":  swap("https://members", "http://members"),
		"a long name":         swap("Oakfield Community", strings.Repeat("a", 81)),
		"more after it":       clientsPinned + "{}\n",
	} {
		if back, err := ParseOIDCClients([]byte(body)); !errors.Is(err, ErrKindValue) || back != nil {
			t.Errorf("%s: %+v, %v; want ErrKindValue", name, back, err)
		} else if strings.Contains(err.Error(), "Oakfield") || strings.Contains(err.Error(), "example.com") || strings.Contains(err.Error(), "ZZZ") {
			t.Errorf("%s: the error quotes a value: %v", name, err)
		}
	}
	many := func(n int) (out []OIDCClient) {
		for i := range n {
			c := examplePlatform("a")
			c.ClientID = c.ClientID[:25] + string(rune('a'+i))
			out = append(out, c)
		}
		return out
	}
	for n, ok := range map[int]bool{0: false, 1: true, 20: true, 21: false} {
		if _, err := Canonical(KindOIDCClients, many(n)); (err == nil) != ok {
			t.Errorf("%d platforms: %v", n, err)
		}
	}
}

func TestTheProvidersFormIsPinned(t *testing.T) {
	want := Federation{Issuer: "https://login.example/realm", ClientID: "mentor"}
	got, err := Canonical(KindFederation, want)
	if err != nil || string(got) != federationPinned {
		t.Fatalf("the stored form is\n%s\n%v; want\n%s", got, err, federationPinned)
	}
	if back, there, err := SnapshotFederation(map[string][]byte{PathFederation: got}); err != nil || !there || back != want {
		t.Errorf("it reads back as %+v, %v, %v", back, there, err)
	}
	if back, there, err := SnapshotFederation(nil); err != nil || there || back != (Federation{}) {
		t.Errorf("a snapshot with no file: %+v, %v, %v", back, there, err)
	}
	for name, body := range map[string]string{
		"no file at all":  "",
		"an unknown key":  strings.Replace(federationPinned, `"mentor"`, `"mentor", "secret": "x"`, 1),
		"a missing key":   "{\n  \"issuer\": \"https://login.example/realm\"\n}\n",
		"a query":         strings.Replace(federationPinned, "/realm", "/realm?x=1", 1),
		"no client":       strings.Replace(federationPinned, "mentor", "", 1),
		"a space":         strings.Replace(federationPinned, "mentor", "a b", 1),
		"256 characters":  strings.Replace(federationPinned, "mentor", strings.Repeat("a", 256), 1),
		"513 in the name": strings.Replace(federationPinned, "/realm", "/"+strings.Repeat("a", 513-len("https://login.example/")), 1),
		"more after it":   federationPinned + "{}\n",
	} {
		if back, there, err := SnapshotFederation(map[string][]byte{PathFederation: []byte(body)}); !errors.Is(err, ErrKindValue) || there || back != (Federation{}) {
			t.Errorf("%s: %+v, %v, %v; want ErrKindValue", name, back, there, err)
		} else if strings.Contains(err.Error(), "login.example") {
			t.Errorf("%s: the error quotes a value: %v", name, err)
		}
	}
}

func TestThePairwiseSubject(t *testing.T) {
	client, member := strings.Repeat("a", 26), MemberID(strings.Repeat("b", 26))
	const want = "cXuYijnLJhSquLxv9fNRs4-B-gVycfH2omg00c8Uj4E"
	got := PairwiseSubject(client, member)
	if got != want || len(got) != 43 {
		t.Errorf("the subject is %q, want %q", got, want)
	}
	for name, other := range map[string]string{
		"another platform": PairwiseSubject(strings.Repeat("c", 26), member),
		"another member":   PairwiseSubject(client, MemberID(strings.Repeat("c", 26))),
		"the parts run on": PairwiseSubject(client+"b", member[1:]),
	} {
		if other == got {
			t.Errorf("%s has the same subject", name)
		}
	}
}
