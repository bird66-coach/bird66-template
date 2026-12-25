// Package config is the one reader of the environment, for the instance and the migrator.
//
// Every value either command runs with is read here, at start, and validated before
// anything is built. A bad value stops the instance with a named error; nothing half-runs. Dev and
// live differ only in these values: there is no build tag and no divergent code path
// anywhere else in the tree.
//
// Only the commands import this package. Every other package receives the values it needs
// from the composition root.
package config

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The sentinels. Each is wrapped with the name of the variable it refuses, and never with
// its value: a value may be a secret pasted into the wrong variable.
var (
	ErrMissing            = errors.New("config: a required variable is unset")
	ErrInvalid            = errors.New("config: a variable holds a value it may not")
	ErrForbiddenModel     = errors.New("config: the model is forbidden")
	ErrSupplierHost       = errors.New("config: a host is the supplier's")
	ErrDependencyVariable = errors.New("config: a variable a dependency would read is set")
	ErrCredentialURL      = errors.New("config: a variable holds a database URL with credentials")
	ErrUnknownVariable    = errors.New("config: a variable with the instance's prefix is not one it reads")
)

// Config is the whole of what the instance is configured with.
type Config struct {
	// DatabaseURL is the Postgres connection string, without credentials: the instance
	// adds each role's name and password itself.
	DatabaseURL string

	// Secret is the instance secret, and the one before it during a rotation.
	Secret SecretConfig

	// Addr is the address the HTTP server listens on.
	Addr string

	// LogLevel is "debug", "info", "warn" or "error".
	LogLevel string

	// Model is the model vendor's configuration.
	Model ModelConfig

	// Voice is the voice service's configuration. An empty Endpoint means no voice
	// service is configured, which is a state and not an error.
	Voice VoiceConfig

	// Console is the operator's console: its origin, the operator's address and the mail
	// relay that carries the enrolment code. An empty Origin means no console is mounted.
	Console ConsoleConfig

	// App is the member app's origin, and how the instance learns a client's address. An
	// empty Origin means no member route is mounted.
	App AppConfig

	// GitHub is the operator's repository and the App the instance publishes with. An empty
	// Repository means publishing is not set up.
	GitHub GitHubConfig

	// AllowList is the outbound hosts the configuration names, sorted and without ports.
	// It is a value: nothing refuses a connection with it at run time.
	AllowList []string
}

// GitHubConfig is the operator's repository and their own GitHub App.
type GitHubConfig struct {
	// Repository is the repository's owner and name, "owner/name". It may stand alone, which
	// is the state before the App is made.
	Repository string

	// AppID is the App's id, and key its private key: both are set or neither is.
	AppID string

	// key is unexported and has no text form here, so that nothing that prints or encodes a
	// Config can reach it.
	key *rsa.PrivateKey
}

// Key is the App's private key, or nil while no App is configured.
func (g GitHubConfig) Key() *rsa.PrivateKey { return g.key }

// Enabled reports whether the instance has an App to publish with.
func (g GitHubConfig) Enabled() bool { return g.key != nil }

// GitHubAPIHost is the one GitHub host the instance calls.
const GitHubAPIHost = "api.github.com"

// SecretConfig is the instance secret, and the one before it during a rotation.
type SecretConfig struct {
	// Current derives the database roles' passwords and the key that seals stored values.
	Current string

	// Previous is the secret before Current, set only during a rotation; empty otherwise.
	Previous string
}

// MigratorConfig is the whole of what the migrator is configured with.
type MigratorConfig struct {
	// DatabaseURL is the superuser's connection string.
	DatabaseURL string

	// LogLevel is "debug", "info", "warn" or "error".
	LogLevel string

	// Secret is the instance secret, and the one before it during a rotation.
	Secret SecretConfig
}

// ModelConfig is the model vendor's configuration.
type ModelConfig struct {
	// Vendor names the model vendor; it is a row of the vendor table.
	Vendor string

	// Endpoint is the vendor's API base URL. Empty means the vendor's default.
	Endpoint string

	// APIKey is the vendor credential.
	APIKey string

	// CoachModel is the coach turn's model.
	CoachModel string

	// EscalationModel is the flagged turn's model. It is configured separately from the
	// coach's: setting one does not move the other.
	EscalationModel string

	// ClassifierModel is the safety classifier's model.
	ClassifierModel string

	// ClassifierTimeoutSeconds bounds one classifier attempt, so a classifier that stops
	// answering ends in the withhold path rather than a long wait.
	ClassifierTimeoutSeconds int
}

// BaseURL returns the configured endpoint, or the vendor's default API host over https.
func (m ModelConfig) BaseURL() string {
	if m.Endpoint != "" {
		return m.Endpoint
	}
	return "https://" + vendors[m.Vendor]
}

// VoiceConfig is the voice service's configuration.
type VoiceConfig struct {
	// Endpoint is the voice service's base URL, or empty when none is configured.
	Endpoint string

	// Voice names the reference voice to clone. The default is the template's stock
	// sample, voice/voices/stock.wav, whose licence sits beside it.
	Voice string

	// TimeoutSeconds bounds one sentence's synthesis.
	TimeoutSeconds int
}

// The model defaults. A model is pinned to an identifier that names one model version: the
// vendor's dated identifier where one is published, and otherwise the one identifier it
// publishes. The escalation takes the coach's model, so a flagged turn does not fall back
// to an older one.
const (
	DefaultCoachModel      = "claude-opus-5-5"
	DefaultEscalationModel = "claude-opus-5-5"
	DefaultClassifierModel = "claude-haiku-4-5"

	// DefaultClassifierTimeoutSeconds bounds one classifier attempt. The classifier sits in
	// front of the coach call on every turn, so one that has not answered in twelve seconds
	// is not coming, and the honest response is the withhold path.
	DefaultClassifierTimeoutSeconds = 12
)

// windows is the size of each known coach model's context, in tokens, from the vendor's own
// page of models (read on 25 December 2026).
var windows = map[string]int{
	DefaultCoachModel: 1_000_000,
}

// unknownWindow is what a model this build does not know is taken to have: the smallest
// window on that page.
const unknownWindow = 200_000

// CoachWindow is the size of the configured coach model's context, in tokens, and whether
// this build knows the model.
func (m ModelConfig) CoachWindow() (tokens int, known bool) {
	if tokens, known = windows[m.CoachModel]; known {
		return tokens, true
	}
	return unknownWindow, false
}

// ConsoleConfig is the operator's console.
type ConsoleConfig struct {
	// Origin is the console's origin, a scheme and a host with an optional port, or empty
	// when no console is configured.
	Origin string

	// Host is the origin's host and port, as a request names it.
	Host string

	// RPID is the origin's host without its port: the WebAuthn relying-party ID.
	RPID string

	// OperatorEmail is the address the enrolment code is sent to, lower-cased.
	OperatorEmail string

	// Mail is the relay the enrolment code is sent through.
	Mail MailConfig
}

// Enabled reports whether a console is configured.
func (c ConsoleConfig) Enabled() bool { return c.Origin != "" }

// AppConfig is the instance's own app, where members sign in.
type AppConfig struct {
	// Origin is the app's origin, a scheme and a host with an optional port, or empty when
	// none is configured. It is the issuer of the sign-in token.
	Origin string

	// Host is the origin's host and port, as a request names it.
	Host string

	// RPID is the origin's host without its port: the relying-party ID of members' passkeys.
	RPID string

	// ClientIPHeader names the one header in which the host's proxy gives a client's
	// address. Empty, the connection's own address is used.
	ClientIPHeader string
}

// Enabled reports whether a member app is configured.
func (a AppConfig) Enabled() bool { return a.Origin != "" }

// MailConfig is the operator's mail relay.
type MailConfig struct {
	// Host is the relay's host name, lower-cased.
	Host string

	// Port is the relay's port.
	Port int

	// TLS is "starttls" or "implicit". There is no plaintext setting.
	TLS string

	// Username and Password authenticate to the relay; both are empty when it takes none.
	Username string
	Password string

	// From is the address the code is sent from.
	From string
}

// The mail defaults: the submission port, upgraded to TLS before anything is sent.
const (
	DefaultMailPort = 587
	DefaultMailTLS  = "starttls"
)

// The voice defaults. There is no default endpoint: unset means no voice service.
const (
	DefaultTTSVoice          = "stock"
	DefaultTTSTimeoutSeconds = 30
)

// vendors is the vendor table: vendor name to the vendor's API host. It holds the one
// vendor the model adapter builds.
var vendors = map[string]string{
	"anthropic": "api.anthropic.com",
}

// supplierDomains are the supplier's domains. No configured outbound host, and not the member
// app's own, may equal one or sit under one.
//
// The list is empty: no domain has been given yet. While it is empty the refusal does
// nothing in production, and it is proven only by the tests' planted list.
var supplierDomains = []string{}

// SupplierDomains returns a copy of the supplier's domains, for the commands to pass to
// anything else that needs the list.
func SupplierDomains() []string {
	return append([]string(nil), supplierDomains...)
}

// dependencyVariables are the variables pgx reads from the environment itself, beneath
// the connection string's own settings, so each applies wherever the database URL is
// silent. pgx has no switch to stop that, so neither command starts while any is set.
//
// Read from github.com/jackc/pgx/v5@v5.10.0/pgconn/config.go:583-606. A pgx upgrade
// re-reads that function and this list.
var dependencyVariables = []string{
	"PGHOST",
	"PGPORT",
	"PGDATABASE",
	"PGUSER",
	"PGPASSWORD",
	"PGPASSFILE",
	"PGAPPNAME",
	"PGCONNECT_TIMEOUT",
	"PGSSLMODE",
	"PGSSLKEY",
	"PGSSLCERT",
	"PGSSLSNI",
	"PGSSLROOTCERT",
	"PGSSLPASSWORD",
	"PGSSLNEGOTIATION",
	"PGTARGETSESSIONATTRS",
	"PGSERVICE",
	"PGSERVICEFILE",
	"PGTZ",
	"PGOPTIONS",
	"PGMINPROTOCOLVERSION",
	"PGMAXPROTOCOLVERSION",
	"PGCHANNELBINDING",
	"PGREQUIREAUTH",
}

// ForbiddenCoachModelFragments are substrings that may never appear in a configured model
// identifier.
//
// The model they name is not offered under zero data retention, and every model call
// requires zero data retention. They are fragments matched as substrings, not identifiers
// matched for equality: a dated identifier or a vendor alias is not equal to any fixed
// string, and the rule is about the model.
//
// The model adapter keeps its own copy of this rule and refuses the model again when it is
// built and before each call. Nothing ties the two copies together: change both.
var ForbiddenCoachModelFragments = []string{
	"fable-5",
}

// IsForbiddenCoachModel reports whether a model identifier names a forbidden model.
func IsForbiddenCoachModel(model string) bool {
	normalised := strings.ToLower(strings.TrimSpace(model))
	for _, fragment := range ForbiddenCoachModelFragments {
		if strings.Contains(normalised, fragment) {
			return true
		}
	}
	return false
}

// variable is one row of the variables table.
type variable struct {
	name     string
	fallback string
	required bool
	// apply validates a value and stores it. It returns a sentinel when the value is
	// refused.
	apply func(c *Config, v string) error
}

// consoleOriginVariable is the variable that makes an instance console-enabled; its row
// below and Variables() name it by this one constant.
const consoleOriginVariable = "INSTANCE_CONSOLE_ORIGIN"

// appOriginVariable is the variable that mounts the member app: its row and load name it.
const appOriginVariable = "INSTANCE_APP_ORIGIN"

// variables is the table, in the order Load checks it.
var variables = []variable{
	{name: "INSTANCE_DATABASE_URL", required: true, apply: func(c *Config, v string) error {
		if !databaseURL(v) || !oneDatabase(v) {
			return ErrInvalid
		}
		c.DatabaseURL = v
		return nil
	}},
	{name: "INSTANCE_SECRET", required: true, apply: func(c *Config, v string) error {
		return currentSecret(&c.Secret, v)
	}},
	{name: "INSTANCE_SECRET_PREVIOUS", apply: func(c *Config, v string) error {
		return previousSecret(&c.Secret, v)
	}},
	{name: "INSTANCE_ADDR", fallback: "127.0.0.1:8080", apply: func(c *Config, v string) error {
		if !listenAddr(v) {
			return ErrInvalid
		}
		c.Addr = v
		return nil
	}},
	{name: "INSTANCE_LOG_LEVEL", fallback: "info", apply: func(c *Config, v string) error {
		return level(&c.LogLevel, v)
	}},
	{name: "INSTANCE_VENDOR", fallback: "anthropic", apply: func(c *Config, v string) error {
		if _, ok := vendors[v]; !ok {
			return ErrInvalid
		}
		c.Model.Vendor = v
		return nil
	}},
	{name: "INSTANCE_VENDOR_ENDPOINT", apply: func(c *Config, v string) error {
		if v != "" && !endpointURL(v) {
			return ErrInvalid
		}
		c.Model.Endpoint = v
		return nil
	}},
	{name: "INSTANCE_VENDOR_API_KEY", required: true, apply: func(c *Config, v string) error {
		c.Model.APIKey = v
		return nil
	}},
	{name: "INSTANCE_MODEL_COACH", fallback: DefaultCoachModel, apply: func(c *Config, v string) error {
		c.Model.CoachModel = v
		return permittedModel(v)
	}},
	{name: "INSTANCE_MODEL_ESCALATION", fallback: DefaultEscalationModel, apply: func(c *Config, v string) error {
		c.Model.EscalationModel = v
		return permittedModel(v)
	}},
	{name: "INSTANCE_MODEL_CLASSIFIER", fallback: DefaultClassifierModel, apply: func(c *Config, v string) error {
		c.Model.ClassifierModel = v
		return permittedModel(v)
	}},
	{name: "INSTANCE_CLASSIFIER_TIMEOUT_SECONDS", fallback: strconv.Itoa(DefaultClassifierTimeoutSeconds), apply: func(c *Config, v string) error {
		n, ok := seconds(v)
		if !ok {
			return ErrInvalid
		}
		c.Model.ClassifierTimeoutSeconds = n
		return nil
	}},
	{name: "INSTANCE_TTS_ENDPOINT", apply: func(c *Config, v string) error {
		if v != "" && !endpointURL(v) {
			return ErrInvalid
		}
		c.Voice.Endpoint = v
		return nil
	}},
	{name: "INSTANCE_TTS_VOICE", fallback: DefaultTTSVoice, apply: func(c *Config, v string) error {
		if !voiceName.MatchString(v) {
			return ErrInvalid
		}
		c.Voice.Voice = v
		return nil
	}},
	{name: "INSTANCE_TTS_TIMEOUT_SECONDS", fallback: strconv.Itoa(DefaultTTSTimeoutSeconds), apply: func(c *Config, v string) error {
		n, ok := seconds(v)
		if !ok {
			return ErrInvalid
		}
		c.Voice.TimeoutSeconds = n
		return nil
	}},
	{name: consoleOriginVariable, apply: func(c *Config, v string) error {
		if v == "" {
			return nil
		}
		origin, host, rpid, ok := surfaceOrigin(v, func(name string) bool { return name == "localhost" })
		if !ok {
			return ErrInvalid
		}
		c.Console.Origin, c.Console.Host, c.Console.RPID = origin, host, rpid
		return nil
	}},
	{name: "INSTANCE_OPERATOR_EMAIL", apply: func(c *Config, v string) error {
		return address(&c.Console.OperatorEmail, v)
	}},
	{name: "INSTANCE_MAIL_HOST", apply: func(c *Config, v string) error {
		if v != "" && !mailHost(v) {
			return ErrInvalid
		}
		c.Console.Mail.Host = normaliseHost(v)
		return nil
	}},
	{name: "INSTANCE_MAIL_PORT", fallback: strconv.Itoa(DefaultMailPort), apply: func(c *Config, v string) error {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 65535 {
			return ErrInvalid
		}
		c.Console.Mail.Port = n
		return nil
	}},
	{name: "INSTANCE_MAIL_TLS", fallback: DefaultMailTLS, apply: func(c *Config, v string) error {
		if v != "starttls" && v != "implicit" {
			return ErrInvalid
		}
		c.Console.Mail.TLS = v
		return nil
	}},
	{name: "INSTANCE_MAIL_USERNAME", apply: func(c *Config, v string) error {
		c.Console.Mail.Username = v
		return nil
	}},
	{name: "INSTANCE_MAIL_PASSWORD", apply: func(c *Config, v string) error {
		// The username's row is applied before this one: the table is in order.
		if (v == "") != (c.Console.Mail.Username == "") {
			return ErrInvalid
		}
		c.Console.Mail.Password = v
		return nil
	}},
	{name: "INSTANCE_MAIL_FROM", apply: func(c *Config, v string) error {
		return address(&c.Console.Mail.From, v)
	}},
	{name: appOriginVariable, apply: func(c *Config, v string) error {
		if v == "" {
			return nil
		}
		origin, host, name, ok := surfaceOrigin(v, func(name string) bool {
			return name == "localhost" || strings.HasSuffix(name, ".localhost")
		})
		// The console's row is applied before this one. Cookies ignore ports, so two origins
		// of one host name would share them.
		if !ok || name == c.Console.RPID {
			return ErrInvalid
		}
		c.App.Origin, c.App.Host, c.App.RPID = origin, host, name
		return nil
	}},
	{name: "INSTANCE_CLIENT_IP_HEADER", apply: func(c *Config, v string) error {
		if v != "" && !headerName.MatchString(v) {
			return ErrInvalid
		}
		c.App.ClientIPHeader = v
		return nil
	}},
	{name: gitHubRepositoryVariable, apply: func(c *Config, v string) error {
		if v != "" && !repository(v) {
			return ErrInvalid
		}
		c.GitHub.Repository = v
		return nil
	}},
	{name: gitHubAppIDVariable, apply: func(c *Config, v string) error {
		if v != "" && !appID.MatchString(v) {
			return ErrInvalid
		}
		c.GitHub.AppID = v
		return nil
	}},
	{name: gitHubKeyVariable, apply: func(c *Config, v string) error {
		if v == "" {
			return nil
		}
		key, ok := appKey(v)
		if !ok {
			return ErrInvalid
		}
		c.GitHub.key = key
		return nil
	}},
}

// The three GitHub variables, named once: load names the one that is missing.
const (
	gitHubRepositoryVariable = "INSTANCE_GITHUB_REPOSITORY"
	gitHubAppIDVariable      = "INSTANCE_GITHUB_APP_ID"
	gitHubKeyVariable        = "INSTANCE_GITHUB_APP_PRIVATE_KEY"
)

// gitHubMissing names the variable that is missing beside the ones that are set, or "".
// The App's id and key come together, and need the repository.
func gitHubMissing(g GitHubConfig) string {
	switch {
	case g.AppID == "" && g.key == nil:
		return ""
	case g.Repository == "":
		return gitHubRepositoryVariable
	case g.AppID == "":
		return gitHubAppIDVariable
	case g.key == nil:
		return gitHubKeyVariable
	}
	return ""
}

// consoleGroup are the variables a configured console needs, in the order they are named
// when missing.
var consoleGroup = []struct {
	name string
	set  func(c *Config) bool
}{
	{"INSTANCE_OPERATOR_EMAIL", func(c *Config) bool { return c.Console.OperatorEmail != "" }},
	{"INSTANCE_MAIL_HOST", func(c *Config) bool { return c.Console.Mail.Host != "" }},
	{"INSTANCE_MAIL_FROM", func(c *Config) bool { return c.Console.Mail.From != "" }},
}

// migratorVariable is one row of the migrator's table.
type migratorVariable struct {
	name     string
	fallback string
	required bool
	apply    func(c *MigratorConfig, v string) error
}

// migratorVariables is the migrator's table, in the order LoadMigrator checks it.
var migratorVariables = []migratorVariable{
	{name: "DATABASE_URL", required: true, apply: func(c *MigratorConfig, v string) error {
		if !databaseURL(v) || !hasUser(v) || !oneDatabase(v) {
			return ErrInvalid
		}
		c.DatabaseURL = v
		return nil
	}},
	{name: "INSTANCE_SECRET", required: true, apply: func(c *MigratorConfig, v string) error {
		return currentSecret(&c.Secret, v)
	}},
	{name: "INSTANCE_SECRET_PREVIOUS", apply: func(c *MigratorConfig, v string) error {
		return previousSecret(&c.Secret, v)
	}},
	{name: "INSTANCE_LOG_LEVEL", fallback: "info", apply: func(c *MigratorConfig, v string) error {
		return level(&c.LogLevel, v)
	}},
}

// VariableNames are the names of the variables the two tables read, the names neither
// command starts with, and which of them a deploy must set.
type VariableNames struct {
	Instance         []string // every variable the instance reads
	Migrator         []string // every variable the migrator reads
	Refused          []string // the dependency variables: neither command starts with one set
	InstanceRequired []string // what the instance cannot start without
	ConsoleRequired  []string // what a console-enabled instance needs besides: the origin and its group
	MigratorRequired []string // what the migrator cannot start without
}

// Variables returns the tables' names, for a check that a deploy's variables are ones
// these tables read. It reads the tables only, and each call returns new slices.
func Variables() VariableNames {
	var n VariableNames
	for _, v := range variables {
		n.Instance = append(n.Instance, v.name)
		if v.required {
			n.InstanceRequired = append(n.InstanceRequired, v.name)
		}
	}
	n.ConsoleRequired = append(n.ConsoleRequired, consoleOriginVariable)
	for _, g := range consoleGroup {
		n.ConsoleRequired = append(n.ConsoleRequired, g.name)
	}
	for _, v := range migratorVariables {
		n.Migrator = append(n.Migrator, v.name)
		if v.required {
			n.MigratorRequired = append(n.MigratorRequired, v.name)
		}
	}
	n.Refused = append(n.Refused, dependencyVariables...)
	return n
}

// Load reads the instance's configuration from the environment and validates every value.
// It is the only reader of the environment in the instance.
func Load() (Config, error) {
	return load(os.LookupEnv, os.Environ, supplierDomains)
}

// LoadMigrator reads the migrator's configuration from the environment and validates every
// value. It is the only reader of the environment in the migrator.
func LoadMigrator() (MigratorConfig, error) {
	return loadMigrator(os.LookupEnv)
}

// dependencyVariable returns the first dependency variable set, or "".
func dependencyVariable(lookup func(string) (string, bool)) string {
	for _, name := range dependencyVariables {
		if v, ok := lookup(name); ok && v != "" {
			return name
		}
	}
	return ""
}

// loadMigrator is LoadMigrator over any lookup. It does not run the credential refusal:
// its one database variable carries the superuser's.
func loadMigrator(lookup func(string) (string, bool)) (MigratorConfig, error) {
	if name := dependencyVariable(lookup); name != "" {
		return MigratorConfig{}, fmt.Errorf("%w: %s", ErrDependencyVariable, name)
	}
	var c MigratorConfig
	for _, vr := range migratorVariables {
		v, _ := lookup(vr.name)
		v = strings.TrimSpace(v)
		if v == "" {
			if vr.required {
				return MigratorConfig{}, fmt.Errorf("%w: %s", ErrMissing, vr.name)
			}
			v = vr.fallback
		}
		if err := vr.apply(&c, v); err != nil {
			return MigratorConfig{}, fmt.Errorf("%w: %s", err, vr.name)
		}
	}
	return c, nil
}

// load is Load over any lookup, any environment and any supplier list, so the tests never
// read the environment. The first failure is returned.
func load(lookup func(string) (string, bool), environ func() []string, suppliers []string) (Config, error) {
	if name := dependencyVariable(lookup); name != "" {
		return Config{}, fmt.Errorf("%w: %s", ErrDependencyVariable, name)
	}
	if name := credentialVariable(environ()); name != "" {
		return Config{}, fmt.Errorf("%w: %s", ErrCredentialURL, name)
	}
	if name := unknownVariable(environ()); name != "" {
		return Config{}, fmt.Errorf("%w: %s", ErrUnknownVariable, name)
	}

	var c Config
	for _, vr := range variables {
		v, _ := lookup(vr.name)
		v = strings.TrimSpace(v)
		if v == "" {
			if vr.required {
				return Config{}, fmt.Errorf("%w: %s", ErrMissing, vr.name)
			}
			v = vr.fallback
		}
		if err := vr.apply(&c, v); err != nil {
			return Config{}, fmt.Errorf("%w: %s", err, vr.name)
		}
	}

	if c.Console.Enabled() {
		for _, g := range consoleGroup {
			if !g.set(&c) {
				return Config{}, fmt.Errorf("%w: %s", ErrMissing, g.name)
			}
		}
	}

	if c.App.Enabled() {
		// The code is sent through the relay the console's group configures.
		if !c.Console.Enabled() {
			return Config{}, fmt.Errorf("%w: %s", ErrMissing, consoleOriginVariable)
		}
		// Members' identities stay with the operator (FR-50).
		if supplierHost(hostOf(c.App.Origin), suppliers) {
			return Config{}, fmt.Errorf("%w: %s", ErrSupplierHost, appOriginVariable)
		}
	}

	if name := gitHubMissing(c.GitHub); name != "" {
		return Config{}, fmt.Errorf("%w: %s", ErrMissing, name)
	}

	type outbound struct{ host, from string }
	var hosts []outbound
	modelFrom := "INSTANCE_VENDOR"
	if c.Model.Endpoint != "" {
		modelFrom = "INSTANCE_VENDOR_ENDPOINT"
	}
	hosts = append(hosts, outbound{hostOf(c.Model.BaseURL()), modelFrom})
	if c.Voice.Endpoint != "" {
		hosts = append(hosts, outbound{hostOf(c.Voice.Endpoint), "INSTANCE_TTS_ENDPOINT"})
	}
	if c.Console.Enabled() {
		hosts = append(hosts, outbound{c.Console.Mail.Host, "INSTANCE_MAIL_HOST"})
	}
	if c.GitHub.Repository != "" {
		// With the repository alone the one call is the App's making, from the console.
		hosts = append(hosts, outbound{GitHubAPIHost, gitHubRepositoryVariable})
	}

	seen := map[string]bool{}
	for _, h := range hosts {
		if supplierHost(h.host, suppliers) {
			return Config{}, fmt.Errorf("%w: %s", ErrSupplierHost, h.from)
		}
		if !seen[h.host] {
			seen[h.host] = true
			c.AllowList = append(c.AllowList, h.host)
		}
	}
	sort.Strings(c.AllowList)
	return c, nil
}

// supplierHost reports whether a host is one of the supplier's domains or sits under one.
func supplierHost(host string, suppliers []string) bool {
	for _, d := range suppliers {
		d = normaliseHost(d)
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

// instancePrefix begins the name of every variable the instance reads.
const instancePrefix = "INSTANCE_"

// unknownVariable returns the first variable, by name, that begins with the instance's
// prefix, holds more than space, and is in neither table; or "". A setting nobody reads
// would leave an operator believing that it works, and a rule of the floor has no setting,
// so the start is refused. The migrator does not ask: it holds nothing of the floor's.
func unknownVariable(environ []string) string {
	known := map[string]bool{}
	for _, v := range variables {
		known[v.name] = true
	}
	for _, v := range migratorVariables {
		known[v.name] = true
	}
	first := ""
	for _, kv := range environ {
		name, value, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(name, instancePrefix) || known[name] || strings.TrimSpace(value) == "" {
			continue
		}
		if first == "" || name < first {
			first = name
		}
	}
	return first
}

// credentialVariable returns the first variable, by name, whose value is a Postgres URL
// carrying a user, a password or a password file, in its address or its query; or "".
// The instance holds no database credential: it derives each role's login itself.
func credentialVariable(environ []string) string {
	sorted := append([]string(nil), environ...)
	sort.Strings(sorted)
	for _, kv := range sorted {
		name, value, _ := strings.Cut(kv, "=")
		if credentialURL(strings.TrimSpace(value)) {
			return name
		}
	}
	return ""
}

func credentialURL(v string) bool {
	lower := strings.ToLower(v)
	var rest string
	switch {
	case strings.HasPrefix(lower, "postgres://"):
		rest = v[len("postgres://"):]
	case strings.HasPrefix(lower, "postgresql://"):
		rest = v[len("postgresql://"):]
	default:
		return false
	}
	authority := rest
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		authority = rest[:i]
	}
	if strings.Contains(authority, "@") {
		return true
	}
	_, query, ok := strings.Cut(rest, "?")
	if !ok {
		return false
	}
	query, _, _ = strings.Cut(query, "#")
	q, _ := url.ParseQuery(query)
	for k := range q {
		switch strings.ToLower(k) {
		case "user", "password", "passfile":
			return true
		}
	}
	return false
}

// minSecret is the shortest instance secret accepted, in bytes.
const minSecret = 32

// secretValue reports whether v may be an instance secret: at least 32 bytes, each a
// printable ASCII character other than a space.
func secretValue(v string) bool {
	if len(v) < minSecret {
		return false
	}
	for i := 0; i < len(v); i++ {
		if v[i] < 0x21 || v[i] > 0x7E {
			return false
		}
	}
	return true
}

func currentSecret(s *SecretConfig, v string) error {
	if !secretValue(v) {
		return ErrInvalid
	}
	s.Current = v
	return nil
}

// previousSecret is unset outside a rotation; when set, it follows the secret's rule and
// differs from the current secret.
func previousSecret(s *SecretConfig, v string) error {
	if v == "" {
		return nil
	}
	if !secretValue(v) || v == s.Current {
		return ErrInvalid
	}
	s.Previous = v
	return nil
}

func level(dst *string, v string) error {
	if !logLevel(v) {
		return ErrInvalid
	}
	*dst = v
	return nil
}

// oneDatabase reports whether a database URL's path names one database.
func oneDatabase(v string) bool {
	u, err := url.Parse(v)
	if err != nil {
		return false
	}
	name := strings.TrimPrefix(u.Path, "/")
	return strings.HasPrefix(u.Path, "/") && name != "" && !strings.Contains(name, "/")
}

// hasUser reports whether a database URL carries a user name.
func hasUser(v string) bool {
	u, err := url.Parse(v)
	return err == nil && u.User != nil && u.User.Username() != ""
}

func permittedModel(model string) error {
	if IsForbiddenCoachModel(model) {
		return ErrForbiddenModel
	}
	return nil
}

// normaliseHost lower-cases a host and removes one trailing dot.
func normaliseHost(h string) string {
	return strings.TrimSuffix(strings.ToLower(h), ".")
}

// hostOf returns a URL's host, normalised and without its port.
func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return normaliseHost(u.Hostname())
}

func isLoopback(host string) bool {
	switch normaliseHost(host) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

// endpointURL reports whether v is an endpoint URL: https, or http to a loopback host, with
// a host, and with no user information, query or fragment.
//
// The host is ASCII. The HTTP transport converts a non-ASCII host to its ASCII form before
// it dials, so a look-alike character would reach a host the supplier refusal never saw. A
// port, when given, is one a connection can use.
func endpointURL(v string) bool {
	u, err := url.Parse(v)
	if err != nil {
		return false
	}
	host := u.Hostname()
	if normaliseHost(host) == "" || !ascii(host) || u.User != nil {
		return false
	}
	if p := u.Port(); p != "" {
		if n, err := strconv.Atoi(p); err != nil || n < 1 || n > 65535 {
			return false
		}
	}
	if u.RawQuery != "" || u.ForceQuery || strings.Contains(v, "#") {
		return false
	}
	switch u.Scheme {
	case "https":
		return true
	case "http":
		return isLoopback(host)
	}
	return false
}

// databaseQueryKeys are the only query keys a database URL may carry. Every other key pgx
// reads from the query, host, hostaddr, service, servicefile, passfile and options among
// them, would let the query override what the rule below checked.
var databaseQueryKeys = map[string]bool{
	"sslmode":          true,
	"connect_timeout":  true,
	"application_name": true,
}

// sslModes are pgx's six sslmode words.
var sslModes = map[string]bool{
	"disable": true, "allow": true, "prefer": true, "require": true, "verify-ca": true, "verify-full": true,
}

// databaseURL reports whether v is a Postgres URL with a host that carries TLS unless the
// host is on the same machine.
//
// The scheme is matched in lower case and exactly, as pgx matches it: pgx reads any other
// string as keyword and value pairs, which can name a different host from the one checked
// here.
func databaseURL(v string) bool {
	if !strings.HasPrefix(v, "postgres://") && !strings.HasPrefix(v, "postgresql://") {
		return false
	}
	u, err := url.Parse(v)
	if err != nil {
		return false
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return false
	}
	host := u.Hostname()
	if host == "" {
		return false
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return false
	}
	for k := range q {
		if !databaseQueryKeys[k] {
			return false
		}
	}
	if q.Has("sslmode") && !sslModes[q.Get("sslmode")] {
		return false
	}
	if q.Has("connect_timeout") {
		if n, err := strconv.Atoi(q.Get("connect_timeout")); err != nil || n < 0 {
			return false
		}
	}
	if isLoopback(host) {
		return true
	}
	switch q.Get("sslmode") {
	case "require", "verify-ca", "verify-full":
		return true
	}
	return false
}

func ascii(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// surfaceOrigin reads the origin of the console or the app: https, or http to a name local
// admits, with a host name that can be a WebAuthn relying-party ID (which an IP address
// cannot) and has no trailing dot, an optional port, and nothing after the host but one
// optional slash. It returns the origin and the host as a browser sends them, the scheme's
// default port dropped from both, and the host's name alone, which is the relying-party ID.
func surfaceOrigin(v string, local func(name string) bool) (origin, host, rpid string, ok bool) {
	u, err := url.Parse(v)
	if err != nil || u.User != nil || u.RawQuery != "" || u.ForceQuery || strings.Contains(v, "#") {
		return "", "", "", false
	}
	if u.Path != "" && u.Path != "/" {
		return "", "", "", false
	}
	name := u.Hostname()
	if name == "" || !ascii(name) || net.ParseIP(name) != nil || strings.HasSuffix(name, ".") {
		return "", "", "", false
	}
	name = strings.ToLower(name)
	if !hostName.MatchString(name) || !relyingParty(name) {
		return "", "", "", false
	}
	defaultPort := "443"
	switch u.Scheme {
	case "https":
	case "http":
		if !local(name) {
			return "", "", "", false
		}
		defaultPort = "80"
	default:
		return "", "", "", false
	}
	host = name
	if p := u.Port(); p != "" || strings.HasSuffix(u.Host, ":") {
		// An empty port after the colon, a zero-padded port and a port out of range are
		// refused: a browser would never send the first two as given.
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != p {
			return "", "", "", false
		}
		if p != defaultPort {
			host = name + ":" + p
		}
	}
	return u.Scheme + "://" + host, host, name, true
}

// relyingParty reports whether a host name can be a WebAuthn relying-party ID: a domain, or
// localhost. The doors' library refuses any other at startup, and names no variable.
func relyingParty(name string) bool {
	labels := strings.Split(name, ".")
	for _, l := range labels {
		if len(l) > 63 {
			return false
		}
	}
	_, err := strconv.ParseUint(labels[len(labels)-1], 0, 64)
	return len(name) <= 253 && err != nil && (len(labels) > 1 || name == "localhost")
}

// headerName is an HTTP header's name.
var headerName = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

// hostName is a host name of labels of letters, digits and hyphens.
var hostName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

// mailHost reports whether v is a relay host name: ASCII, not a URL, not an IP address (the
// relay's certificate is checked against the name), no port.
func mailHost(v string) bool {
	h := normaliseHost(v)
	return h != "" && ascii(h) && net.ParseIP(h) == nil && hostName.MatchString(h)
}

// emailAddress is one plain address: no display name, no angle brackets, no spaces.
var emailAddress = regexp.MustCompile(`^[a-z0-9._%+-]+@[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

// address stores an optional address, lower-cased, or refuses one that is not plain.
func address(dst *string, v string) error {
	if v == "" {
		return nil
	}
	v = strings.ToLower(v)
	if !emailAddress.MatchString(v) {
		return ErrInvalid
	}
	*dst = v
	return nil
}

// repository reports whether v is a repository's owner and name, in GitHub's characters.
func repository(v string) bool {
	owner, name, ok := strings.Cut(v, "/")
	return ok && repositoryOwner.MatchString(owner) && repositoryName.MatchString(name) && name != "." && name != ".."
}

var (
	repositoryOwner = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,99}$`)
	repositoryName  = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)
	appID           = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)
)

// minKeyBits is the shortest App key accepted. GitHub's own are of this length.
const minKeyBits = 2048

// appKey reads the App's private key: one PEM block, RSA, PKCS#1 as GitHub gives it or
// PKCS#8. A value on one line with a written \n for each line's end is how an .env file or a
// JSON paste carries it, and is read as the lines it stands for.
func appKey(v string) (*rsa.PrivateKey, bool) {
	if !strings.Contains(v, "\n") {
		v = strings.ReplaceAll(v, `\n`, "\n")
	}
	block, rest := pem.Decode([]byte(v))
	if block == nil || strings.TrimSpace(string(rest)) != "" {
		return nil, false
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		other, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, false
		}
		var ok bool
		if key, ok = other.(*rsa.PrivateKey); !ok {
			return nil, false
		}
	}
	if key.N.BitLen() < minKeyBits || key.Validate() != nil {
		return nil, false
	}
	return key, true
}

func listenAddr(v string) bool {
	_, port, err := net.SplitHostPort(v)
	if err != nil {
		return false
	}
	n, err := strconv.Atoi(port)
	return err == nil && n >= 0 && n <= 65535
}

func logLevel(v string) bool {
	switch v {
	case "debug", "info", "warn", "error":
		return true
	}
	return false
}

// seconds parses a whole number of seconds from 1 to 600.
func seconds(v string) (int, bool) {
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, false
	}
	if n < 1 || n > 600 {
		return 0, false
	}
	return n, true
}

var voiceName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
