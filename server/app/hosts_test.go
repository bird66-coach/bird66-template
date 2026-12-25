package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"mentor.example/server/core"
)

func hostSettings(app string) HostSettings {
	return HostSettings{AppOrigin: app, ConsoleOrigin: "https://console.oakfield.example", Supplier: func(host string) bool {
		return host == "supplier.example" || strings.HasSuffix(host, ".supplier.example")
	}}
}

func onPlatform(c PlatformChange) Change { return Change{Field: "oidc_clients", Platform: &c} }
func onProvider(c ProviderChange) Change { return Change{Field: "federation", Provider: &c} }

// configured is a file of the head under configuration/, empty when it holds none.
func (b *bench) configured(path string) (body, kind, checks string) {
	b.t.Helper()
	if err := b.super.QueryRowContext(context.Background(),
		`SELECT coalesce((SELECT convert_from(body, 'UTF8') FROM configuration_file f WHERE f.revision_id = r.revision_id AND path = $2), ''), change_kind, checks
		 FROM revision r WHERE revision_id = $1`, b.read().RevisionID, path).Scan(&body, &kind, &checks); err != nil {
		b.t.Fatal(err)
	}
	return body, kind, checks
}

func TestAPlatformIsSaved(t *testing.T) {
	b := newBench(t)
	const path = "configuration/oidc-clients.json"
	first := PlatformChange{Act: PlatformAdd, Name: "Oakfield Community", Addresses: []string{"https://members.example.com/return?a=1&b=2"}}

	if _, err := b.try(onPlatform(first)); !errors.Is(err, ErrNoAppOrigin) {
		t.Fatalf("a save before the writer knows where it is served: %v", err)
	}
	b.ServedAt(hostSettings("https://app.oakfield.example"))

	platforms := func() []core.OIDCClient {
		t.Helper()
		body, kind, checks := b.configured(path)
		if kind != "configuration" || !strings.Contains(checks, `"field": "oidc_clients"`) {
			t.Errorf("the revision is a %q, checked as %s", kind, checks)
		}
		if body == "" {
			return nil
		}
		got, err := core.ParseOIDCClients([]byte(body))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	hashed := func(name string, s Saved) string {
		t.Helper()
		if len(s.Secret) != 43 || strings.Trim(s.Secret, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_") != "" {
			t.Errorf("%s: the secret has %d characters", name, len(s.Secret))
		}
		var held int
		if err := b.super.QueryRowContext(context.Background(), `SELECT count(*) FROM revision r LEFT JOIN configuration_file f USING (revision_id)
			WHERE position($1 IN r::text) > 0 OR position($1 IN convert_from(f.body, 'UTF8')) > 0`, s.Secret).Scan(&held); err != nil || held != 0 {
			t.Errorf("%s: %d rows hold the secret itself, %v", name, held, err)
		}
		sum := sha256.Sum256([]byte(s.Secret))
		return hex.EncodeToString(sum[:])
	}

	added := b.save(onPlatform(first))
	want := core.OIDCClient{ClientID: added.ClientID, DisplayName: first.Name, SecretSHA256: hashed("added", added), RedirectURIs: first.Addresses}
	if got := platforms(); !reflect.DeepEqual(got, []core.OIDCClient{want}) {
		t.Fatalf("the file holds %+v, want %+v", got, want)
	}
	other := b.save(onPlatform(first))
	if other.ClientID == added.ClientID || other.Secret == added.Secret {
		t.Error("two platforms have one identifier or one secret")
	}

	at := func(id string) core.OIDCClient {
		t.Helper()
		for _, c := range platforms() {
			if c.ClientID == id {
				return c
			}
		}
		t.Fatal("the platform is gone")
		return core.OIDCClient{}
	}
	edit := PlatformChange{Act: PlatformEdit, ClientID: added.ClientID, Name: "Oakfield", Addresses: []string{"https://new.example.com/", "https://New.example.com/"}}
	changed := b.save(onPlatform(edit))
	want.DisplayName, want.RedirectURIs = edit.Name, edit.Addresses
	if got := at(added.ClientID); !reflect.DeepEqual(got, want) || changed.Secret != "" || changed.ClientID != added.ClientID {
		t.Errorf("a change left %+v, want %+v, and its answer had a secret: %v", got, want, changed.Secret != "")
	}
	if again, err := b.try(onPlatform(edit)); err != nil || !again.Unchanged || again.Secret != "" {
		t.Errorf("the same change again: unchanged %v, %v", again.Unchanged, err)
	}
	renewed := b.save(onPlatform(PlatformChange{Act: PlatformNewSecret, ClientID: added.ClientID}))
	want.SecretSHA256 = hashed("renewed", renewed)
	if got := at(added.ClientID); !reflect.DeepEqual(got, want) || renewed.Secret == added.Secret || renewed.ClientID != added.ClientID {
		t.Errorf("a new secret left %+v, want %+v", got, want)
	}
	if got := at(other.ClientID); got.SecretSHA256 != hashed("other", other) || got.DisplayName != first.Name {
		t.Errorf("the other platform moved: %+v", got)
	}
	if _, _, checks := b.configured(path); strings.Contains(checks, "key_shapes") {
		t.Error("a new secret has no text to read, and its record says the key shapes read it")
	}

	for _, id := range []string{added.ClientID, other.ClientID} {
		if gone := b.save(onPlatform(PlatformChange{Act: PlatformRemove, ClientID: id})); gone.Secret != "" {
			t.Error("a removal's answer has a secret")
		}
	}
	if slices.Contains(b.paths(), path) || platforms() != nil {
		t.Error("with no platform left the file is still there")
	}

	set := func(change func(*PlatformChange)) Change {
		c := first
		c.Addresses = slices.Clone(first.Addresses)
		change(&c)
		return onPlatform(c)
	}
	uris := func(uris ...string) Change { return set(func(c *PlatformChange) { c.Addresses = uris }) }
	var eleven []string
	for i := range 11 {
		eleven = append(eleven, fmt.Sprintf("https://a.example.com/%d", i))
	}
	for name, c := range map[string]struct {
		change Change
		want   Invalid
	}{
		"no act":             {set(func(c *PlatformChange) { c.Act = "" }), Invalid{Field: "oidc_clients", Reason: "wrong_value"}},
		"an add with an id":  {set(func(c *PlatformChange) { c.ClientID = added.ClientID }), Invalid{Field: "oidc_clients", Reason: "wrong_value"}},
		"a change with none": {set(func(c *PlatformChange) { c.Act = PlatformEdit }), Invalid{Field: "oidc_clients", Reason: "wrong_value"}},
		"a removal and a name": {onPlatform(PlatformChange{Act: PlatformRemove, ClientID: added.ClientID, Name: "x"}),
			Invalid{Field: "oidc_clients", Reason: "wrong_value"}},
		"a removal of none":  {onPlatform(PlatformChange{Act: PlatformRemove, ClientID: added.ClientID}), Invalid{Field: "oidc_clients", Reason: "unknown_platform"}},
		"a secret for none":  {onPlatform(PlatformChange{Act: PlatformNewSecret, ClientID: added.ClientID}), Invalid{Field: "oidc_clients", Reason: "unknown_platform"}},
		"a change of none":   {onPlatform(edit), Invalid{Field: "oidc_clients", Reason: "unknown_platform"}},
		"no name":            {set(func(c *PlatformChange) { c.Name = "" }), Invalid{Field: "display_name", Reason: "no_name"}},
		"81 characters":      {set(func(c *PlatformChange) { c.Name = strings.Repeat("a", 81) }), Invalid{Field: "display_name", Reason: "too_long"}},
		"no address":         {uris(), Invalid{Field: "redirect_uris", Reason: "no_addresses"}},
		"eleven":             {uris(eleven...), Invalid{Field: "redirect_uris", Reason: "too_many_addresses"}},
		"513 bytes":          {uris("https://a.example.com/" + strings.Repeat("a", 491)), Invalid{Field: "redirect_uris", Reason: "too_long", Row: 1}},
		"http":               {uris(eleven[0], "http://a.example.com/"), Invalid{Field: "redirect_uris", Reason: "not_an_address", Row: 2}},
		"a local name":       {uris("http://localhost/"), Invalid{Field: "redirect_uris", Reason: "not_an_address", Row: 1}},
		"twice":              {uris(eleven[0], eleven[1], eleven[0]), Invalid{Field: "redirect_uris", Reason: "duplicate_address", Row: 3}},
		"the supplier":       {uris("https://supplier.example/"), Invalid{Field: "redirect_uris", Reason: "supplier_host", Row: 1}},
		"under the supplier": {uris(eleven[0], "https://a.Supplier.example:8443/"), Invalid{Field: "redirect_uris", Reason: "supplier_host", Row: 2}},
		"the app":            {uris("https://App.oakfield.example/x"), Invalid{Field: "redirect_uris", Reason: "own_host", Row: 1}},
		"the console":        {uris("https://console.oakfield.example:8443/x"), Invalid{Field: "redirect_uris", Reason: "own_host", Row: 1}},
	} {
		if got := refused[*Invalid](b, name, c.change); *got != c.want {
			t.Errorf("%s: %+v, want %+v", name, *got, c.want)
		}
	}
	key := "AK" + "IA" + strings.Repeat("Q", 16)
	for name, c := range map[string]Change{
		"a key in the name":      set(func(c *PlatformChange) { c.Name = "Oakfield " + key }),
		"a key in an address":    uris(eleven[0], "https://a.example.com/"+key),
		"a key for an issuer":    onProvider(ProviderChange{Issuer: "https://login.example.com/" + key, ClientID: "mentor"}),
		"a key as an identifier": onProvider(ProviderChange{Issuer: "https://login.example.com/", ClientID: key}),
	} {
		if got := refused[*Refusal](b, name, c); len(got.Findings) != 1 || !got.Findings[0].Withheld {
			t.Errorf("%s: %d findings", name, len(got.Findings))
		}
	}

	// An instance served over http, which is a local one, takes local names too.
	b.ServedAt(hostSettings("http://app.localhost:8080"))
	for i := range 20 {
		b.save(onPlatform(PlatformChange{Act: PlatformAdd, Name: "Oakfield", Addresses: []string{fmt.Sprintf("http://p%d.localhost:9000/back", i)}}))
	}
	if got := refused[*Invalid](b, "the 21st", onPlatform(first)); *got != (Invalid{Field: "oidc_clients", Reason: "too_many_platforms"}) {
		t.Errorf("the 21st: %+v", *got)
	}
}

func TestTheProviderIsSaved(t *testing.T) {
	b := newBench(t)
	const path = "configuration/federation.json"
	one := ProviderChange{Issuer: "https://login.example.com/realm", ClientID: "mentor"}
	if _, err := b.try(onProvider(one)); !errors.Is(err, ErrNoAppOrigin) {
		t.Fatalf("a save before the writer knows where it is served: %v", err)
	}
	b.ServedAt(hostSettings("https://app.oakfield.example"))
	holds := func(name string, want core.Federation) {
		t.Helper()
		body, _, _ := b.configured(path)
		if want == (core.Federation{}) {
			if body != "" {
				t.Errorf("%s: the file is %s", name, body)
			}
			return
		}
		if got, err := core.ParseFederation([]byte(body)); err != nil || got != want {
			t.Errorf("%s: %+v, %v; want %+v", name, got, err, want)
		}
	}
	if s := b.save(onProvider(one)); s.Secret != "" || s.ClientID != "" {
		t.Error("a provider's save answers as a platform's does")
	}
	holds("set", core.Federation{Issuer: one.Issuer, ClientID: "mentor"})
	b.save(onProvider(ProviderChange{Issuer: "https://other.example.com", ClientID: "two"}))
	holds("changed", core.Federation{Issuer: "https://other.example.com", ClientID: "two"})
	b.save(onProvider(ProviderChange{Remove: true}))
	holds("removed", core.Federation{})

	for name, c := range map[string]struct {
		change ProviderChange
		want   Invalid
	}{
		"a removal with a value": {ProviderChange{Remove: true, Issuer: one.Issuer}, Invalid{Field: "federation", Reason: "wrong_value"}},
		"nothing":                {ProviderChange{}, Invalid{Field: "issuer", Reason: "not_an_address"}},
		"a query":                {ProviderChange{Issuer: one.Issuer + "?x=1", ClientID: "a"}, Invalid{Field: "issuer", Reason: "not_an_address"}},
		"http":                   {ProviderChange{Issuer: "http://login.example.com", ClientID: "a"}, Invalid{Field: "issuer", Reason: "not_an_address"}},
		"the supplier":           {ProviderChange{Issuer: "https://id.supplier.example", ClientID: "a"}, Invalid{Field: "issuer", Reason: "supplier_host"}},
		"this instance":          {ProviderChange{Issuer: "https://app.oakfield.example", ClientID: "a"}, Invalid{Field: "issuer", Reason: "own_host"}},
		"no client":              {ProviderChange{Issuer: one.Issuer}, Invalid{Field: "client_id", Reason: "not_a_client_id"}},
		"a space":                {ProviderChange{Issuer: one.Issuer, ClientID: "a b"}, Invalid{Field: "client_id", Reason: "not_a_client_id"}},
		"256 characters":         {ProviderChange{Issuer: one.Issuer, ClientID: strings.Repeat("a", 256)}, Invalid{Field: "client_id", Reason: "too_long"}},
	} {
		if got := refused[*Invalid](b, name, onProvider(c.change)); *got != c.want {
			t.Errorf("%s: %+v, want %+v", name, *got, c.want)
		}
	}
}

// TestAPlatformServesByTheServedRecords holds a platform to a complete record for each of
// its hosts, in what is served and never in a draft.
func TestAPlatformServesByTheServedRecords(t *testing.T) {
	b := newBench(t)
	b.ServedAt(hostSettings("https://app.oakfield.example"))
	b.save(onPlatform(PlatformChange{Act: PlatformAdd, Name: "Oakfield", Addresses: []string{"https://one.example.com/", "https://two.example.org/"}}))
	b.save(onProvider(ProviderChange{Issuer: "https://login.example.net", ClientID: "mentor"}))
	provider := core.Party{Role: "identity_provider", Host: "login.example.net"}
	var s Served
	if s.Platforms() != nil || s.TermsName(provider) != "" {
		t.Error("something is served before anything is")
	}
	if _, there := s.Provider(); there {
		t.Error("a provider is served before anything is")
	}
	asks := func(name string, want bool) {
		t.Helper()
		b.serve(&s)
		if got := s.Platforms(); len(got) != 1 || s.PlatformMayServe(got[0]) != want {
			t.Errorf("%s: the platform may serve: %v, want %v", name, !want, want)
		}
	}
	asks("no record", false)
	b.save(recordOf("oidc_client", "", "one.example.com", whole))
	asks("the first host's alone", false)
	b.save(removal("oidc_client", "", "one.example.com"))
	b.save(recordOf("oidc_client", "", "example.org", whole))
	asks("the second host's alone", false)
	b.save(recordOf("oidc_client", "", "one.example.com", whole))
	asks("both", true)
	if s.PlatformMayServe(core.OIDCClient{}) {
		t.Error("a platform with no address may serve")
	}

	named := whole
	named.Name = "Oakfield Login"
	b.save(recordOf("identity_provider", "", "example.net", named))
	if s.TermsName(provider) != "" {
		t.Error("the draft's record names the provider")
	}
	b.serve(&s)
	if got, there := s.Provider(); !there || got.ClientID != "mentor" || s.TermsName(got.Party()) != "Oakfield Login" {
		t.Errorf("the provider served is %+v, %v, named %q", got, there, s.TermsName(got.Party()))
	}

	for _, path := range []string{core.PathOIDCClients, core.PathFederation} {
		if next, word, err := b.servable(b.read().RevisionID, map[string][]byte{path: []byte("{}\n")}); err == nil || word != wordSnapshotDamaged || next.RevisionID != "" {
			t.Errorf("%s does not read: %q, %v", path, word, err)
		}
	}
}

func TestTheHostsRead(t *testing.T) {
	b := newBench(t)
	b.ServedAt(hostSettings("https://app.oakfield.example"))
	ctx, served := context.Background(), &Served{}
	read := func() Hosts {
		t.Helper()
		h, err := b.Hosts(ctx, served)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	if got := read(); got.Platforms == nil || len(got.Platforms) != 0 || got.Provider != nil || got.AppOrigin != "https://app.oakfield.example" || got.MaxPlatforms != 20 || got.MaxAddresses != 10 {
		t.Errorf("an empty draft reads as %+v", got)
	}
	save := func(c Change) {
		t.Helper()
		if _, err := b.try(c); err != nil {
			t.Fatal(err)
		}
	}
	save(onPlatform(PlatformChange{Act: PlatformAdd, Name: "Oakfield", Addresses: []string{"https://a.example.com/cb", "https://b.example.org/cb", "https://a.example.com/two"}}))
	save(onProvider(ProviderChange{Issuer: "https://login.example.net/realm", ClientID: "mentor"}))
	save(recordOf("oidc_client", "", "a.example.com", ProcessorRecord{Name: "A", TermsVersion: "v", Training: "off", HumanAccess: "none", DPA: "2026-01-01"}))
	got := read()
	if len(got.Platforms) != 1 || got.Provider == nil {
		t.Fatalf("the draft reads as %+v", got)
	}
	p := got.Platforms[0]
	if len(p.Hosts) != 2 || p.Hosts[0].Host != "a.example.com" || !p.Hosts[0].Draft.MayServe || p.Hosts[0].Served.MayServe || p.Hosts[1].Draft.MayServe || p.Served || len(p.Addresses) != 3 {
		t.Errorf("the platform reads as %+v", p)
	}
	if got.Provider.Host.Host != "login.example.net" || got.Provider.Host.Draft.MayServe || got.Provider.Served || got.Provider.ClientID != "mentor" {
		t.Errorf("the provider reads as %+v", got.Provider)
	}

	// Both are parties in use from the draft on, each once, whether they are served or not.
	inUse := func() (out []string) {
		t.Helper()
		tab := b.processors([]core.Party{{Role: core.RoleMailRelay, Host: "smtp.mail.example"}}, served)
		for _, row := range tab.Parties {
			if row.InUse {
				out = append(out, row.Role+" "+row.Host)
			}
		}
		return out
	}
	drafted := []string{"mail_relay smtp.mail.example", "oidc_client a.example.com", "oidc_client b.example.org", "identity_provider login.example.net"}
	if got := inUse(); !slices.Equal(got, drafted) {
		t.Errorf("the parties of the draft are %v, want %v", got, drafted)
	}
	served.Set(Snapshot{Platforms: []core.OIDCClient{{ClientID: p.ClientID, RedirectURIs: []string{"https://a.example.com/cb", "https://old.example.org/cb"}}},
		Provider: core.Federation{Issuer: "https://login.example.net/realm", ClientID: "mentor"}})
	if got := inUse(); !slices.Equal(got, append(slices.Clone(drafted), "oidc_client old.example.org")) {
		t.Errorf("with one served, the parties are %v", got)
	}
	if got := read(); !got.Platforms[0].Served || !got.Provider.Served {
		t.Errorf("what is served reads as %+v, %+v", got.Platforms[0], got.Provider)
	}
	if got := served.Hosts(); !slices.Equal(got, []string{"a.example.com", "old.example.org", "login.example.net"}) {
		t.Errorf("the served hosts are %v", got)
	}
}
