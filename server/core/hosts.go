package core

import (
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// The two kinds of the Sign-in and hosts tab: the platforms that send their members to this
// instance to sign in, and the operator's own identity provider, to which it sends members
// (FR-50; D-11, AD-17). A platform's secret is not here: the file holds its hash.

const (
	// KindOIDCClients is a list of OIDCClient.
	KindOIDCClients Kind = "oidc_clients"
	// KindFederation is a Federation.
	KindFederation Kind = "federation"

	FieldOIDCClients = "oidc_clients"
	FieldFederation  = "federation"
)

// The parts of the two, as their stored keys and as a fault names them.
const (
	PartClientID     = "client_id"
	PartDisplayName  = "display_name"
	PartRedirectURIs = "redirect_uris"
	PartIssuer       = "issuer"
)

// The bounds of the two kinds.
const (
	maxPlatforms    = 20
	maxRedirects    = 10
	maxAddress      = 512 // bytes, for a redirect address and an issuer
	maxProviderName = 255 // a client identifier at the provider
)

// The faults of a platform and a provider, beside the ones every text has.
const (
	FaultNotAnAddress     ShapeFault = "not_an_address"
	FaultNoAddresses      ShapeFault = "no_addresses"
	FaultDuplicateAddress ShapeFault = "duplicate_address"
	FaultTooManyAddresses ShapeFault = "too_many_addresses"
	FaultTooManyPlatforms ShapeFault = "too_many_platforms"
	FaultNotAClientID     ShapeFault = "not_a_client_id"
)

// OIDCClient is a platform as it is registered. The addresses are kept byte for byte as the
// operator typed them, since the provider compares them so.
type OIDCClient struct {
	ClientID     string   `json:"client_id"`
	DisplayName  string   `json:"display_name"`
	SecretSHA256 string   `json:"secret_sha256"`
	RedirectURIs []string `json:"redirect_uris"`
}

// Parties are the platform as the processor terms name it: one for each different host of its
// addresses, in the order the addresses have. All must be covered before it may serve.
func (c OIDCClient) Parties() []Party {
	var out []Party
	for _, uri := range c.RedirectURIs {
		if p := (Party{Role: RoleOIDCClient, Host: AddressHost(uri)}); !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// Federation is the identity provider the operator already runs: its issuer, exactly as its
// own document gives it, and this instance's client identifier there. The zero value is none.
type Federation struct {
	Issuer   string `json:"issuer"`
	ClientID string `json:"client_id"`
}

// Party is the provider as the processor terms name it.
func (f Federation) Party() Party {
	return Party{Role: RoleIdentityProvider, Host: AddressHost(f.Issuer)}
}

// addressParts splits an address that Address has passed, or anything else as far as it goes:
// its scheme, its host and its port.
func addressParts(uri string) (scheme, host, port string) {
	scheme, rest, _ := strings.Cut(uri, "://")
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		rest = rest[:i]
	}
	host, port, _ = strings.Cut(rest, ":")
	return scheme, asciiLower(host), port
}

// AddressHost is the host of an address, in lower case and without its port.
func AddressHost(uri string) string {
	_, host, _ := addressParts(uri)
	return host
}

// notInAnAddress are the printable characters an address never holds as they stand. A browser
// reads a backslash as a slash, so an address with one could name another host to it than to
// this reader.
const notInAnAddress = "#*\\\"<>^`{|}"

// Address holds a text to the form of a redirect address or, with no query, of an issuer: an
// absolute https address with a host name of two labels or more and no user part. With local
// set, http is taken as well, for localhost and the names under it alone.
func Address(uri string, local bool) error {
	if len(uri) > maxAddress {
		return FaultTooLong
	}
	for i := range len(uri) {
		if c := uri[i]; c <= ' ' || c > '~' || strings.IndexByte(notInAnAddress, c) >= 0 {
			return FaultNotAnAddress
		}
	}
	scheme, host, port := addressParts(uri)
	switch {
	case scheme == "https":
		if _, err := HostName(host); err != nil {
			return FaultNotAnAddress
		}
	case scheme == "http" && local:
		if !partyHost(host) || host != "localhost" && !strings.HasSuffix(host, ".localhost") {
			return FaultNotAnAddress
		}
	default:
		return FaultNotAnAddress
	}
	// What stands between the slashes and the path is a host and a port and nothing else: a
	// user part is caught here, as is a colon with no number after it.
	after := strings.TrimPrefix(uri, scheme+"://")
	authority := after[:len(host)]
	if port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
			return FaultNotAnAddress
		}
		authority = after[:len(host)+1+len(port)]
	}
	if rest := strings.TrimPrefix(after, authority); rest != "" && rest[0] != '/' && rest[0] != '?' {
		return FaultNotAnAddress
	}
	return nil
}

// IssuerAddress holds a text to the form of an issuer.
func IssuerAddress(uri string, local bool) error {
	if err := Address(uri, local); err != nil {
		return err
	}
	if strings.Contains(uri, "?") {
		return FaultNotAnAddress
	}
	return nil
}

// ProviderClientID holds a text to the form of a client identifier at the provider: 1 to 255
// printable characters with no space.
func ProviderClientID(text string) error {
	if len(text) > maxProviderName {
		return FaultTooLong
	}
	if text == "" || strings.ContainsFunc(text, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return FaultNotAClientID
	}
	return nil
}

// Fault holds a platform's name and addresses to their form and returns the first part at
// fault with why; row is the address's place, counted from 1, and 0 for any other part.
func (c OIDCClient) Fault(local bool) (part string, row int, fault error) {
	if err := NameShape(c.DisplayName); err != nil {
		return PartDisplayName, 0, err
	}
	if !strings.ContainsFunc(c.DisplayName, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		return PartDisplayName, 0, FaultNoName
	}
	switch {
	case len(c.RedirectURIs) == 0:
		return PartRedirectURIs, 0, FaultNoAddresses
	case len(c.RedirectURIs) > maxRedirects:
		return PartRedirectURIs, 0, FaultTooManyAddresses
	}
	for i, uri := range c.RedirectURIs {
		if err := Address(uri, local); err != nil {
			return PartRedirectURIs, i + 1, err
		}
		if slices.Contains(c.RedirectURIs[:i], uri) {
			return PartRedirectURIs, i + 1, FaultDuplicateAddress
		}
	}
	return "", 0, nil
}

// PlatformLimits is how many platforms there may be, and how many addresses each.
func PlatformLimits() (platforms, addresses int) { return maxPlatforms, maxRedirects }

var (
	clientID   = regexp.MustCompile(`^[a-z2-7]{26}$`)
	secretHash = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

type clientsFile struct {
	Clients []OIDCClient `json:"clients"`
}

var clientsForm = fileForm{keys: []string{"clients"}, rows: map[string]fileForm{
	"clients": {keys: []string{PartClientID, PartDisplayName, "secret_sha256", PartRedirectURIs}},
}}

// clientsValue is a value of the kind, in stored order: by client identifier. Whether http is
// taken for a local name turns on where this instance is served, which a file does not say:
// the save asks that, and a file may hold either.
func clientsValue(value any) ([]OIDCClient, error) {
	given, ok := value.([]OIDCClient)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a list of platforms", ErrKindValue, value)
	}
	if len(given) == 0 || len(given) > maxPlatforms {
		return nil, fmt.Errorf("%w: %d platforms", ErrKindValue, len(given))
	}
	clients := slices.Clone(given)
	slices.SortFunc(clients, func(a, b OIDCClient) int { return cmp.Compare(a.ClientID, b.ClientID) })
	for i, c := range clients {
		if part, _, fault := c.Fault(true); fault != nil {
			return nil, fmt.Errorf("%w: a platform's %s: %w", ErrKindValue, part, fault)
		}
		switch {
		case !clientID.MatchString(c.ClientID):
			return nil, fmt.Errorf("%w: a platform's client identifier", ErrKindValue)
		case !secretHash.MatchString(c.SecretSHA256):
			return nil, fmt.Errorf("%w: a platform's secret is not a hash", ErrKindValue)
		case i > 0 && clients[i-1].ClientID == c.ClientID:
			return nil, fmt.Errorf("%w: two platforms with one client identifier", ErrKindValue)
		}
	}
	return clients, nil
}

// checkClients holds the platforms to their form. The lexicon does not read them: a platform's
// name is its own. So it returns an error or nothing, and never a finding.
func checkClients(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	_, err := clientsValue(value)
	return nil, err
}

func canonicalClients(value any) ([]byte, error) {
	clients, err := clientsValue(value)
	if err != nil {
		return nil, err
	}
	return canonicalJSON(clientsFile{Clients: clients})
}

// ParseOIDCClients reads a stored file of platforms back.
func ParseOIDCClients(body []byte) ([]OIDCClient, error) {
	var f clientsFile
	if err := readStrict(clientsForm, body, &f); err != nil {
		return nil, err
	}
	if err := ownForm(KindOIDCClients, f.Clients, body); err != nil {
		return nil, err
	}
	return f.Clients, nil
}

func readClients(_ ContentPath, body []byte) (any, error) { return ParseOIDCClients(body) }

// SnapshotOIDCClients is a snapshot's platforms: none when it holds no such file. A file that
// does not read is an error, and never "none".
func SnapshotOIDCClients(files map[string][]byte) ([]OIDCClient, error) {
	body, ok := files[PathOIDCClients]
	if !ok {
		return nil, nil
	}
	return ParseOIDCClients(body)
}

var federationForm = fileForm{keys: []string{PartIssuer, PartClientID}}

func federationValue(value any) (Federation, error) {
	f, ok := value.(Federation)
	if !ok {
		return Federation{}, fmt.Errorf("%w: %T is not an identity provider", ErrKindValue, value)
	}
	if err := IssuerAddress(f.Issuer, true); err != nil {
		return Federation{}, fmt.Errorf("%w: an issuer: %w", ErrKindValue, err)
	}
	if err := ProviderClientID(f.ClientID); err != nil {
		return Federation{}, fmt.Errorf("%w: a client identifier at the provider: %w", ErrKindValue, err)
	}
	return f, nil
}

func checkFederation(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	_, err := federationValue(value)
	return nil, err
}

func canonicalFederation(value any) ([]byte, error) {
	f, err := federationValue(value)
	if err != nil {
		return nil, err
	}
	return canonicalJSON(f)
}

// ParseFederation reads a stored provider back.
func ParseFederation(body []byte) (Federation, error) {
	var f Federation
	if err := readStrict(federationForm, body, &f); err != nil {
		return Federation{}, err
	}
	if err := ownForm(KindFederation, f, body); err != nil {
		return Federation{}, err
	}
	return f, nil
}

func readFederation(_ ContentPath, body []byte) (any, error) { return ParseFederation(body) }

// SnapshotFederation is a snapshot's provider, and whether it names one. A file that does not
// read is an error, and never "none".
func SnapshotFederation(files map[string][]byte) (Federation, bool, error) {
	body, ok := files[PathFederation]
	if !ok {
		return Federation{}, false, nil
	}
	f, err := ParseFederation(body)
	return f, err == nil, err
}

// PairwiseSubject is the identifier one platform is given for a member, and no other platform
// is (AD-17): 43 characters of base64url. A member identifier is 128 random bits that go to no
// platform, so a subject cannot be worked back and two platforms' subjects cannot be matched.
// The zero bytes keep the three parts apart: neither identifier can hold one.
func PairwiseSubject(clientID string, id MemberID) string {
	sum := sha256.Sum256([]byte("pairwise-subject/1\x00" + clientID + "\x00" + string(id)))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
