package app

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"slices"
	"strings"

	"mentor.example/server/core"
)

// The Sign-in and hosts tab's two fields: the platforms that sign their members in through
// this instance, one at a time, and the operator's own identity provider (FR-50; D-11).

// ErrNoAppOrigin is a save of a platform or a provider on an instance with no address for its
// app: nobody could sign in from there, and no address could be held to the rule on its own.
var ErrNoAppOrigin = errors.New("app: this instance has no app origin")

// The four acts on a platform. A save holds one act on one platform.
const (
	PlatformAdd       = "add"
	PlatformEdit      = "change"
	PlatformNewSecret = "new_secret"
	PlatformRemove    = "remove"
)

// PlatformChange is one act on one platform. An add has no client identifier, which the
// server makes; a new secret and a removal have the identifier alone.
type PlatformChange struct {
	Act       string
	ClientID  string
	Name      string
	Addresses []string
}

// ProviderChange is the operator's identity provider, set or taken away.
type ProviderChange struct {
	Remove   bool
	Issuer   string
	ClientID string
}

// The reason words of the two that are not a core.ShapeFault.
const (
	reasonUnknownPlatform = "unknown_platform"
	reasonSupplierHost    = "supplier_host"
	reasonOwnHost         = "own_host"
)

// HostSettings is what an address is held to beside its form: the app's origin and the
// console's, and whether a host is the scaffold's supplier's or under one.
type HostSettings struct {
	AppOrigin, ConsoleOrigin string
	Supplier                 func(host string) bool
}

// ServedAt tells the writer where the instance is served. Until it is told, no platform and
// no provider can be saved.
func (w *Writer) ServedAt(h HostSettings) { w.hosts = h }

// local reports whether http is taken for a local name: only where the app itself is.
func (h HostSettings) local() bool { return strings.HasPrefix(h.AppOrigin, "http://") }

// bars is why an address of the right form may still not be used, or empty.
func (h HostSettings) bars(uri string) string {
	switch host := core.AddressHost(uri); {
	case h.Supplier(host):
		return reasonSupplierHost
	case host == core.AddressHost(h.AppOrigin), host == core.AddressHost(h.ConsoleOrigin):
		return reasonOwnHost
	}
	return ""
}

// secretBytes is the length of a platform's secret before it is written as 43 characters.
const secretBytes = 32

// newSecret makes a secret and the hash of its characters, which is all that is kept.
func newSecret(random io.Reader) (secret, hash string, err error) {
	bits := make([]byte, secretBytes)
	if _, err := io.ReadFull(random, bits); err != nil {
		return "", "", err
	}
	secret = base64.RawURLEncoding.EncodeToString(bits)
	sum := sha256.Sum256([]byte(secret))
	return secret, hex.EncodeToString(sum[:]), nil
}

// platform holds an act to its shape and makes what it needs: a client identifier for an add,
// and a secret for an add and a new secret. The secret is in the answer to this one save.
func (w *Writer) platform(c PlatformChange) (given, error) {
	if w.hosts.AppOrigin == "" || w.hosts.Supplier == nil {
		return given{}, ErrNoAppOrigin
	}
	named := c.Act != PlatformAdd
	written := c.Act == PlatformAdd || c.Act == PlatformEdit
	if !slices.Contains([]string{PlatformAdd, PlatformEdit, PlatformNewSecret, PlatformRemove}, c.Act) ||
		named != (c.ClientID != "") || !written && (c.Name != "" || len(c.Addresses) > 0) {
		return given{}, &Invalid{Reason: reasonWrongValue}
	}
	client := core.OIDCClient{ClientID: c.ClientID, DisplayName: c.Name, RedirectURIs: slices.Clone(c.Addresses)}
	var out given
	if written {
		if part, row, fault := client.Fault(w.hosts.local()); fault != nil {
			err := invalidPart(part, fault)
			if bad, ok := err.(*Invalid); ok {
				bad.Row = row
			}
			return given{}, err
		}
		out.parts = []part{{field: core.PartDisplayName, text: c.Name}}
		for i, uri := range c.Addresses {
			if reason := w.hosts.bars(uri); reason != "" {
				return given{}, &Invalid{Field: core.PartRedirectURIs, Reason: reason, Row: i + 1}
			}
			out.parts = append(out.parts, part{field: core.PartRedirectURIs, text: uri})
		}
	}
	if c.Act == PlatformAdd {
		id, err := newDocumentID(w.documents.Random)
		if err != nil {
			return given{}, failed("client identifier")
		}
		client.ClientID = string(id)
	}
	if c.Act == PlatformAdd || c.Act == PlatformNewSecret {
		var err error
		if out.secret, client.SecretSHA256, err = newSecret(w.documents.Random); err != nil {
			return given{}, failed("client secret")
		}
	}
	out.clientID = client.ClientID
	out.lay = func(v *values) {
		platforms := slices.Clone(v.platforms)
		at := slices.IndexFunc(platforms, func(have core.OIDCClient) bool { return have.ClientID == client.ClientID })
		switch {
		case c.Act == PlatformAdd:
			platforms = append(platforms, client)
		case at < 0: // barred before this
		case c.Act == PlatformRemove:
			platforms = slices.Delete(platforms, at, at+1)
		case c.Act == PlatformNewSecret:
			platforms[at].SecretSHA256 = client.SecretSHA256
		default:
			platforms[at].DisplayName, platforms[at].RedirectURIs = client.DisplayName, client.RedirectURIs
		}
		v.platforms = platforms
	}
	return out, nil
}

// barsPlatform bars an act on a platform the draft does not hold, and one platform more than
// there is room for.
func barsPlatform(v values, c Change) string {
	if most, _ := core.PlatformLimits(); c.Platform.Act == PlatformAdd {
		if len(v.platforms) >= most {
			return string(core.FaultTooManyPlatforms)
		}
		return ""
	}
	if !slices.ContainsFunc(v.platforms, func(have core.OIDCClient) bool { return have.ClientID == c.Platform.ClientID }) {
		return reasonUnknownPlatform
	}
	return ""
}

// provider holds the operator's provider to its shape. The one key a paste could bring, a
// client secret in the place of the identifier, is looked for as it is in every text.
func (w *Writer) provider(c ProviderChange) (given, error) {
	if w.hosts.AppOrigin == "" || w.hosts.Supplier == nil {
		return given{}, ErrNoAppOrigin
	}
	if c.Remove {
		if c.Issuer != "" || c.ClientID != "" {
			return given{}, &Invalid{Reason: reasonWrongValue}
		}
		return given{lay: func(v *values) { v.provider = core.Federation{} }}, nil
	}
	if err := core.IssuerAddress(c.Issuer, w.hosts.local()); err != nil {
		return given{}, invalidPart(core.PartIssuer, err)
	}
	if reason := w.hosts.bars(c.Issuer); reason != "" {
		return given{}, &Invalid{Field: core.PartIssuer, Reason: reason}
	}
	if err := core.ProviderClientID(c.ClientID); err != nil {
		return given{}, invalidPart(core.PartClientID, err)
	}
	return given{
		lay:   func(v *values) { v.provider = core.Federation{Issuer: c.Issuer, ClientID: c.ClientID} },
		parts: []part{{field: core.PartIssuer, text: c.Issuer}, {field: core.PartClientID, text: c.ClientID}},
	}, nil
}

var platformField = field{
	name: core.FieldOIDCClients, kind: core.KindOIDCClients, takes: takesPlatform,
	checks: []string{core.CheckShape, core.CheckKeyShapes}, bar: barsPlatform,
	texts: func(c Change) []part {
		if c.Platform.Act != PlatformAdd && c.Platform.Act != PlatformEdit {
			return nil
		}
		return []part{{field: core.PartDisplayName, text: c.Platform.Name}}
	},
	value: func(v values) any {
		if len(v.platforms) == 0 {
			return nil
		}
		return v.platforms
	},
}

var providerField = field{
	name: core.FieldFederation, kind: core.KindFederation, takes: takesProvider,
	checks: []string{core.CheckShape, core.CheckKeyShapes},
	texts: func(c Change) []part {
		if c.Provider.Remove {
			return nil
		}
		return []part{{field: core.PartIssuer, text: c.Provider.Issuer}}
	},
	value: func(v values) any {
		if v.provider == (core.Federation{}) {
			return nil
		}
		return v.provider
	},
}

// Platforms is the platforms the served snapshot holds, whether or not their records let
// them serve.
func (s *Served) Platforms() []core.OIDCClient {
	snap, _ := s.Current()
	return snap.Platforms
}

// Provider is the identity provider the served snapshot names. False is that it names none,
// or that nothing is served.
func (s *Served) Provider() (core.Federation, bool) {
	snap, _ := s.Current()
	return snap.Provider, snap.Provider != (core.Federation{})
}

// PlatformMayServe says whether every party a platform is has a complete record in the
// served snapshot. One host without one shuts the platform, and not that host alone: the
// member is told one name.
func (s *Served) PlatformMayServe(c core.OIDCClient) bool {
	parties := c.Parties()
	for _, p := range parties {
		if may, _ := s.MayServe(p); !may {
			return false
		}
	}
	return len(parties) > 0
}

// TermsName is the name in the served record that speaks for a party, or empty.
func (s *Served) TermsName(p core.Party) string {
	snap, _ := s.Current()
	r, _ := core.RecordFor(p, snap.ProcessorTerms)
	return r.Name
}

// hostParties is every party that platforms and an identity provider are.
func hostParties(platforms []core.OIDCClient, provider core.Federation) []core.Party {
	var out []core.Party
	for _, c := range platforms {
		out = append(out, c.Parties()...)
	}
	if provider != (core.Federation{}) {
		out = append(out, provider.Party())
	}
	return out
}

// Hosts is the hosts of the platforms and of the identity provider the served snapshot names,
// which the outbound list gains (AD-4).
func (s *Served) Hosts() []string {
	provider, _ := s.Provider()
	var out []string
	for _, p := range hostParties(s.Platforms(), provider) {
		out = append(out, p.Host)
	}
	return out
}

// PartyHost is one host a platform or the provider is, with what its records would let it do.
type PartyHost struct {
	Host          string
	Draft, Served Standing
}

// HostPlatform is one of the draft's platforms. Served is whether it is in what is served.
type HostPlatform struct {
	ClientID, Name string
	Addresses      []string // never nil
	Served         bool
	Hosts          []PartyHost
}

// HostProvider is the draft's identity provider.
type HostProvider struct {
	Issuer, ClientID string
	Served           bool
	Host             PartyHost
}

// Hosts is what the Sign-in and hosts tab reads of the write path. AppOrigin is empty where
// there is no app, and then nothing here can be saved.
type Hosts struct {
	RevisionID, AppOrigin string
	Platforms             []HostPlatform // never nil
	Provider              *HostProvider
	MaxPlatforms          int
	MaxAddresses          int
}

// Hosts reads the head draft's platforms and provider beside what is served.
func (w *Writer) Hosts(ctx context.Context, served *Served) (Hosts, error) {
	head, v, err := w.head(ctx)
	if err != nil {
		return Hosts{}, err
	}
	hostOf := func(p core.Party) PartyHost {
		row := partyRow(p, v.records, served)
		return PartyHost{Host: row.Host, Draft: row.Draft, Served: row.Served}
	}
	out := Hosts{RevisionID: head.RevisionID, AppOrigin: w.hosts.AppOrigin, Platforms: []HostPlatform{}}
	out.MaxPlatforms, out.MaxAddresses = core.PlatformLimits()
	for _, c := range v.platforms {
		p := HostPlatform{ClientID: c.ClientID, Name: c.DisplayName, Addresses: listed(c.RedirectURIs)}
		p.Served = slices.ContainsFunc(served.Platforms(), func(s core.OIDCClient) bool { return s.ClientID == c.ClientID })
		for _, party := range c.Parties() {
			p.Hosts = append(p.Hosts, hostOf(party))
		}
		out.Platforms = append(out.Platforms, p)
	}
	if v.provider != (core.Federation{}) {
		now, _ := served.Provider()
		out.Provider = &HostProvider{Issuer: v.provider.Issuer, ClientID: v.provider.ClientID, Served: now == v.provider, Host: hostOf(v.provider.Party())}
	}
	return out, nil
}
