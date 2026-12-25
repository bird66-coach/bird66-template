package config

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

// Every test here calls load or loadMigrator with a map. None calls Load or sets a
// variable, so the environment of the process running the tests cannot reach them.

// testSecret is a valid instance secret.
const testSecret = "CONFIG-TEST-SECRET-0001-xxxxxxxxxxxxxxxx"

// base is the smallest environment that loads. Its database URL carries no user: a user
// would trip the credential refusal.
func base() map[string]string {
	return map[string]string{
		"INSTANCE_DATABASE_URL":   "postgres://localhost:5432/app",
		"INSTANCE_SECRET":         testSecret,
		"INSTANCE_VENDOR_API_KEY": "placeholder-credential",
	}
}

func with(overrides map[string]string) map[string]string {
	env := base()
	for k, v := range overrides {
		env[k] = v
	}
	return env
}

func without(names ...string) map[string]string {
	env := base()
	for _, n := range names {
		delete(env, n)
	}
	return env
}

func lookup(env map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	}
}

// environ is the map as the process environment's NAME=value strings.
func environ(env map[string]string) func() []string {
	return func() []string {
		out := make([]string, 0, len(env))
		for k, v := range env {
			out = append(out, k+"="+v)
		}
		return out
	}
}

func loadEnv(env map[string]string) (Config, error) { return load(lookup(env), environ(env), nil) }

// refused asserts err is the sentinel wrapped with the variable's name.
func refused(t *testing.T, label string, err, sentinel error, name string) {
	t.Helper()
	if !errors.Is(err, sentinel) {
		t.Errorf("%s: err = %v, want %v", label, err, sentinel)
		return
	}
	if !strings.Contains(err.Error(), ": "+name) {
		t.Errorf("%s: err = %q does not name %s", label, err, name)
	}
}

func TestTheDefaults(t *testing.T) {
	c, err := loadEnv(base())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := Config{
		DatabaseURL: "postgres://localhost:5432/app",
		Secret:      SecretConfig{Current: testSecret},
		Addr:        "127.0.0.1:8080",
		LogLevel:    "info",
		Model: ModelConfig{
			Vendor:                   "anthropic",
			APIKey:                   "placeholder-credential",
			CoachModel:               "claude-opus-5-5",
			EscalationModel:          "claude-opus-5-5",
			ClassifierModel:          "claude-haiku-4-5",
			ClassifierTimeoutSeconds: 12,
		},
		Voice:     VoiceConfig{Voice: "stock", TimeoutSeconds: 30},
		Console:   ConsoleConfig{Mail: MailConfig{Port: 587, TLS: "starttls"}},
		AllowList: []string{"api.anthropic.com"},
	}
	if !reflect.DeepEqual(c, want) {
		t.Fatalf("defaults:\n got %+v\nwant %+v", c, want)
	}
	if got := c.Model.BaseURL(); got != "https://api.anthropic.com" {
		t.Fatalf("BaseURL() = %q", got)
	}
}

func TestTheForbiddenModelIsRefusedInEverySlot(t *testing.T) {
	models := []string{
		"claude-fable-5", "CLAUDE-FABLE-5", "  fable-5  ", "claude-fable-5-20260901",
		"claude-fable-5-latest", "Claude-Fable-5-Preview", "anthropic/claude-fable-5",
	}
	for _, slot := range []string{"INSTANCE_MODEL_COACH", "INSTANCE_MODEL_ESCALATION", "INSTANCE_MODEL_CLASSIFIER"} {
		for _, m := range models {
			_, err := loadEnv(with(map[string]string{slot: m}))
			refused(t, slot+"="+m, err, ErrForbiddenModel, slot)
		}
	}
	for _, m := range []string{"claude-opus-5-5", "claude-haiku-4-5"} {
		if IsForbiddenCoachModel(m) {
			t.Errorf("permitted model %q was refused", m)
		}
	}
}

func TestARequiredVariableUnsetOrEmptyIsMissing(t *testing.T) {
	for _, name := range []string{"INSTANCE_DATABASE_URL", "INSTANCE_SECRET", "INSTANCE_VENDOR_API_KEY"} {
		_, err := loadEnv(without(name))
		refused(t, name+" unset", err, ErrMissing, name)
		for _, v := range []string{"", "   "} {
			_, err := loadEnv(with(map[string]string{name: v}))
			refused(t, name+" empty", err, ErrMissing, name)
		}
	}
}

// refusals are the table's refusals, one case each, with a value each refuses.
var refusals = []struct{ name, value string }{
	{"INSTANCE_ADDR", "x"},
	{"INSTANCE_ADDR", "127.0.0.1:99999"},
	{"INSTANCE_LOG_LEVEL", "verbose"},
	{"INSTANCE_VENDOR", "nosuchvendor"},
	{"INSTANCE_CLASSIFIER_TIMEOUT_SECONDS", "0"},
	{"INSTANCE_TTS_ENDPOINT", "https://h.test/?"},
	{"INSTANCE_TTS_VOICE", "../x"},
	{"INSTANCE_TTS_TIMEOUT_SECONDS", "abc"},
	{"INSTANCE_TTS_TIMEOUT_SECONDS", "0"},
	{"INSTANCE_TTS_TIMEOUT_SECONDS", "601"},
	{"INSTANCE_CONSOLE_ORIGIN", "ftp://console.example.test"},
	{"INSTANCE_OPERATOR_EMAIL", "Operator <op@example.test>"},
	{"INSTANCE_MAIL_HOST", "smtp://relay.example.test"},
	{"INSTANCE_MAIL_HOST", "127.0.0.1"},
	{"INSTANCE_MAIL_PORT", "0"},
	{"INSTANCE_MAIL_TLS", "none"},
	{"INSTANCE_MAIL_FROM", "not an address"},
	{"INSTANCE_APP_ORIGIN", "ftp://app.example.test"},
	{"INSTANCE_CLIENT_IP_HEADER", "X Real IP"},
}

func TestEachRefusedValueIsInvalid(t *testing.T) {
	for _, r := range refusals {
		_, err := loadEnv(with(map[string]string{r.name: r.value}))
		refused(t, r.name+"="+r.value, err, ErrInvalid, r.name)
	}
}

// echoes plants a distinct value per refused variable.
var echoes = []struct{ name, value string }{
	{"INSTANCE_DATABASE_URL", "postgres://db.example.test/ECHO-0001"},
	{"INSTANCE_SECRET", "ECHO-0013-xxxxxxxxxxxxxxxxxxxxx"},
	{"INSTANCE_ADDR", "ECHO-0002"},
	{"INSTANCE_LOG_LEVEL", "ECHO-0003"},
	{"INSTANCE_VENDOR", "ECHO-0004"},
	{"INSTANCE_VENDOR_ENDPOINT", "ftp://ECHO-0005.example.test"},
	{"INSTANCE_MODEL_COACH", "claude-fable-5-ECHO-0006"},
	{"INSTANCE_CLASSIFIER_TIMEOUT_SECONDS", "ECHO-0007"},
	{"INSTANCE_TTS_ENDPOINT", "https://h.test/ECHO-0008?"},
	{"INSTANCE_TTS_VOICE", "../ECHO-0009"},
	{"INSTANCE_TTS_TIMEOUT_SECONDS", "ECHO-0010"},
	{"INSTANCE_CONSOLE_ORIGIN", "ftp://ECHO-0017.example.test"},
	{"INSTANCE_OPERATOR_EMAIL", "ECHO-0018"},
	{"INSTANCE_MAIL_HOST", "ECHO-0019/x"},
	{"INSTANCE_MAIL_PORT", "ECHO-0020"},
	{"INSTANCE_MAIL_TLS", "ECHO-0021"},
	// A password with no username: the plant is the password.
	{"INSTANCE_MAIL_PASSWORD", "ECHO-0022"},
	{"INSTANCE_MAIL_FROM", "ECHO-0023"},
	{"INSTANCE_APP_ORIGIN", "ftp://ECHO-0024.example.test"},
	{"INSTANCE_CLIENT_IP_HEADER", "ECHO-0025:"},
}

func TestNoErrorHoldsTheValueItRefused(t *testing.T) {
	// The supplier and dependency refusals, which sit outside the table.
	for _, c := range []struct {
		name, value string
		err         error
	}{
		{"INSTANCE_VENDOR_ENDPOINT", "https://ECHO-0011.supplier.test", func() error {
			env := with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": "https://ECHO-0011.supplier.test"})
			_, err := load(lookup(env), environ(env), []string{"supplier.test"})
			return err
		}()},
		{"PGOPTIONS", "ECHO-0012", func() error {
			_, err := loadEnv(with(map[string]string{"PGOPTIONS": "ECHO-0012"}))
			return err
		}()},
		// A previous secret equal to the current one: the plant is both.
		{"INSTANCE_SECRET_PREVIOUS", "ECHO-0014-xxxxxxxxxxxxxxxxxxxxxx", func() error {
			_, err := loadEnv(with(map[string]string{
				"INSTANCE_SECRET":          "ECHO-0014-xxxxxxxxxxxxxxxxxxxxxx",
				"INSTANCE_SECRET_PREVIOUS": "ECHO-0014-xxxxxxxxxxxxxxxxxxxxxx",
			}))
			return err
		}()},
		// The credential refusal, under a name of its own.
		{"OTHER_URL", "ECHO-0015", func() error {
			_, err := loadEnv(with(map[string]string{"OTHER_URL": "postgres://u:ECHO-0015@localhost/d"}))
			return err
		}()},
		// The migrator's database URL with no user.
		{"DATABASE_URL", "ECHO-0016", func() error {
			_, err := loadMigrator(lookup(migratorBase(map[string]string{"DATABASE_URL": "postgres://localhost/ECHO-0016"})))
			return err
		}()},
	} {
		if c.err == nil {
			t.Errorf("%s=%s was accepted, so its error cannot be read", c.name, c.value)
			continue
		}
		if strings.Contains(strings.ToLower(c.err.Error()), strings.ToLower(c.value)) {
			t.Errorf("the error for %s echoes the value it refused: %q", c.name, c.err)
		}
	}
	for _, r := range echoes {
		_, err := loadEnv(with(map[string]string{r.name: r.value}))
		if err == nil {
			t.Errorf("%s=%s was accepted, so its error cannot be read", r.name, r.value)
			continue
		}
		if strings.Contains(err.Error(), r.value) {
			t.Errorf("the error for %s echoes the value it refused: %q", r.name, err)
		}
	}
}

func TestTheDatabaseURL(t *testing.T) {
	for _, v := range []string{
		"postgres://db.example.test/app",
		"postgres://db.example.test/app?sslmode=prefer",
		"postgres:///app?host=/var/run/postgresql",
		"postgres://localhost/",
		"postgres://localhost/a/b",
		"postgres://localhost",
	} {
		_, err := loadEnv(with(map[string]string{"INSTANCE_DATABASE_URL": v}))
		refused(t, v, err, ErrInvalid, "INSTANCE_DATABASE_URL")
	}
	for _, v := range []string{
		"postgres://localhost/app?host=db.example.test&sslmode=disable",
		"postgres://localhost/app?service=x",
		"postgres://localhost/app?options=x",
		"postgres://localhost/app?sslmode=bogus",
		"postgres://localhost/app?connect_timeout=abc",
		"Postgres://localhost/app",
		"POSTGRESQL://localhost/app",
		"Postgres://localhost/a=b host=db.example.test sslmode=disable",
	} {
		_, err := loadEnv(with(map[string]string{"INSTANCE_DATABASE_URL": v}))
		refused(t, v, err, ErrInvalid, "INSTANCE_DATABASE_URL")
	}
	for _, v := range []string{
		"postgres://db.example.test/app?sslmode=require",
		"postgres://localhost/app",
		"postgres://localhost/app?connect_timeout=5&application_name=x",
	} {
		if _, err := loadEnv(with(map[string]string{"INSTANCE_DATABASE_URL": v})); err != nil {
			t.Errorf("INSTANCE_DATABASE_URL %s refused: %v", v, err)
		}
	}
}

func TestACredentialURLAnywhereIsRefused(t *testing.T) {
	for _, c := range []struct{ name, value string }{
		{"DATABASE_URL", "postgres://u:p@localhost/d"},
		{"OTHER_URL", "postgresql://u@db.example.test/d"},
		{"X", "POSTGRESQL://u:p@localhost/d"},
		{"Y", "postgres://localhost/d?user=u&password=p"},
		{"Z", "postgres://localhost/d?passfile=/run/secrets/pgpass"},
		{"INSTANCE_DATABASE_URL", "postgres://u@localhost/d"},
	} {
		_, err := loadEnv(with(map[string]string{c.name: c.value}))
		refused(t, c.name+"="+c.value, err, ErrCredentialURL, c.name)
	}
	for _, v := range []string{"postgres://localhost/d", "https://u:p@example.test/", "postgres-notes"} {
		if _, err := loadEnv(with(map[string]string{"X": v})); err != nil {
			t.Errorf("X=%s refused: %v", v, err)
		}
	}
	_, err := loadEnv(with(map[string]string{
		"ZZ_URL": "postgres://u@localhost/d",
		"AA_URL": "postgres://u@localhost/d",
	}))
	refused(t, "two credential variables", err, ErrCredentialURL, "AA_URL")
}

func TestTheSecret(t *testing.T) {
	for _, name := range []string{"INSTANCE_SECRET", "INSTANCE_SECRET_PREVIOUS"} {
		for _, v := range []string{
			strings.Repeat("s", 31),
			"CONFIG-TEST-SECRET-0002 xxxxxxxxxxxxxxxx",
			"CONFIG-TEST-SECRET-0003-xxxxxxxxxxxxxxx\x80",
		} {
			_, err := loadEnv(with(map[string]string{name: v}))
			refused(t, name+" "+v, err, ErrInvalid, name)
		}
		c, err := loadEnv(with(map[string]string{name: "CONFIG-TEST-SECRET-0004-" + strings.Repeat("x", 8)}))
		if err != nil {
			t.Errorf("%s of 32 bytes refused: %v", name, err)
		} else if name == "INSTANCE_SECRET_PREVIOUS" && c.Secret.Previous == "" {
			t.Error("INSTANCE_SECRET_PREVIOUS was accepted but not kept")
		}
	}
	_, err := loadEnv(with(map[string]string{"INSTANCE_SECRET_PREVIOUS": testSecret}))
	refused(t, "a previous secret equal to the current one", err, ErrInvalid, "INSTANCE_SECRET_PREVIOUS")
}

// migratorBase is the smallest migrator environment that loads, with overrides.
func migratorBase(overrides map[string]string) map[string]string {
	env := map[string]string{
		"DATABASE_URL":    "postgres://admin:pw@localhost:5432/app",
		"INSTANCE_SECRET": testSecret,
	}
	for k, v := range overrides {
		env[k] = v
	}
	return env
}

func TestTheMigratorsConfiguration(t *testing.T) {
	load1 := func(env map[string]string) error {
		_, err := loadMigrator(lookup(env))
		return err
	}
	env := migratorBase(nil)
	delete(env, "DATABASE_URL")
	refused(t, "DATABASE_URL unset", load1(env), ErrMissing, "DATABASE_URL")
	refused(t, "no user", load1(migratorBase(map[string]string{"DATABASE_URL": "postgres://localhost/d"})), ErrInvalid, "DATABASE_URL")
	refused(t, "no TLS", load1(migratorBase(map[string]string{"DATABASE_URL": "postgres://admin@db.example.test/d"})), ErrInvalid, "DATABASE_URL")
	refused(t, "PGOPTIONS", load1(migratorBase(map[string]string{"PGOPTIONS": "set"})), ErrDependencyVariable, "PGOPTIONS")
	refused(t, "a short secret", load1(migratorBase(map[string]string{"INSTANCE_SECRET": strings.Repeat("s", 31)})), ErrInvalid, "INSTANCE_SECRET")
	refused(t, "a space", load1(migratorBase(map[string]string{"INSTANCE_SECRET": "CONFIG-TEST-SECRET-0002 xxxxxxxxxxxxxxxx"})), ErrInvalid, "INSTANCE_SECRET")
	refused(t, "a short previous", load1(migratorBase(map[string]string{"INSTANCE_SECRET_PREVIOUS": strings.Repeat("s", 31)})), ErrInvalid, "INSTANCE_SECRET_PREVIOUS")
	refused(t, "an equal previous", load1(migratorBase(map[string]string{"INSTANCE_SECRET_PREVIOUS": testSecret})), ErrInvalid, "INSTANCE_SECRET_PREVIOUS")
	c, err := loadMigrator(lookup(migratorBase(nil)))
	if err != nil {
		t.Fatalf("a valid migrator configuration refused: %v", err)
	}
	want := MigratorConfig{
		DatabaseURL: "postgres://admin:pw@localhost:5432/app",
		LogLevel:    "info",
		Secret:      SecretConfig{Current: testSecret},
	}
	if !reflect.DeepEqual(c, want) {
		t.Errorf("migrator configuration:\n got %+v\nwant %+v", c, want)
	}
}

func TestTheFirstBadVariableInTheTablesOrderIsNamed(t *testing.T) {
	_, err := loadEnv(with(map[string]string{
		"INSTANCE_ADDR":      "x",
		"INSTANCE_TTS_VOICE": "../x",
	}))
	refused(t, "two bad variables", err, ErrInvalid, "INSTANCE_ADDR")
}

func TestAnEndpointIsHTTPSOrLoopback(t *testing.T) {
	_, err := loadEnv(with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": "http://example.com"}))
	refused(t, "http://example.com", err, ErrInvalid, "INSTANCE_VENDOR_ENDPOINT")
	for _, v := range []string{"https://user@api.example.test", "https://api.example.test/?", "https://api.example.test/#",
		"https://.", "https://api.example.test:99999", "https://api.example.test:0"} {
		_, err := loadEnv(with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": v}))
		refused(t, v, err, ErrInvalid, "INSTANCE_VENDOR_ENDPOINT")
	}
	if _, err := loadEnv(with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": "https://api.example.test:8443"})); err != nil {
		t.Errorf("https://api.example.test:8443 refused: %v", err)
	}
	c, err := loadEnv(with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": "http://127.0.0.1:9"}))
	if err != nil {
		t.Fatalf("http://127.0.0.1:9 refused: %v", err)
	}
	if got := c.Model.BaseURL(); got != "http://127.0.0.1:9" {
		t.Errorf("BaseURL() = %q", got)
	}
}

func TestTheAllowList(t *testing.T) {
	cases := []struct {
		label string
		env   map[string]string
		want  []string
	}{
		{"the vendor's default host", base(), []string{"api.anthropic.com"}},
		{"the endpoint's host", with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": "https://api.example.test/v1"}), []string{"api.example.test"}},
		{"the voice host", with(map[string]string{"INSTANCE_TTS_ENDPOINT": "https://voice.example.test:8443"}), []string{"api.anthropic.com", "voice.example.test"}},
		{"normalised", with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": "HTTPS://API.EXAMPLE.TEST."}), []string{"api.example.test"}},
		{"sorted and unique", with(map[string]string{
			"INSTANCE_VENDOR_ENDPOINT": "https://b.example.test",
			"INSTANCE_TTS_ENDPOINT":    "https://B.example.test",
		}), []string{"b.example.test"}},
		{"sorted", with(map[string]string{
			"INSTANCE_VENDOR_ENDPOINT": "https://z.example.test",
			"INSTANCE_TTS_ENDPOINT":    "https://a.example.test",
		}), []string{"a.example.test", "z.example.test"}},
	}
	for _, c := range cases {
		got, err := loadEnv(c.env)
		if err != nil {
			t.Errorf("%s: %v", c.label, err)
			continue
		}
		if !reflect.DeepEqual(got.AllowList, c.want) {
			t.Errorf("%s: AllowList = %q, want %q", c.label, got.AllowList, c.want)
		}
	}
}

func TestASupplierHostIsRefused(t *testing.T) {
	planted := []string{"supplier.test"}
	load1 := func(env map[string]string) error {
		_, err := load(lookup(env), environ(env), planted)
		return err
	}
	for _, v := range []string{"https://api.supplier.test"} {
		refused(t, v, load1(with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": v})), ErrSupplierHost, "INSTANCE_VENDOR_ENDPOINT")
	}
	for _, v := range []string{"https://supplier.test", "https://api.supplier.test."} {
		refused(t, v, load1(with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": v})), ErrSupplierHost, "INSTANCE_VENDOR_ENDPOINT")
	}
	if err := load1(with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": "https://notsupplier.test"})); err != nil {
		t.Errorf("https://notsupplier.test refused: %v", err)
	}
	// A look-alike character would be dialled as its ASCII form, which the comparison never
	// saw, so a host that is not ASCII is refused before it is compared.
	for _, v := range []string{"https://api.\uff53upplier.test", "https://api\u3002supplier.test"} {
		refused(t, v, load1(with(map[string]string{"INSTANCE_VENDOR_ENDPOINT": v})), ErrInvalid, "INSTANCE_VENDOR_ENDPOINT")
	}
	refused(t, "voice", load1(with(map[string]string{"INSTANCE_TTS_ENDPOINT": "https://voice.supplier.test"})), ErrSupplierHost, "INSTANCE_TTS_ENDPOINT")
}

func TestADependencyVariableIsRefused(t *testing.T) {
	for _, name := range []string{"PGSSLMODE", "PGOPTIONS"} {
		_, err := loadEnv(with(map[string]string{name: "set"}))
		refused(t, name, err, ErrDependencyVariable, name)
	}
	_, err := loadEnv(with(map[string]string{"PGOPTIONS": "   "}))
	refused(t, "PGOPTIONS spaces", err, ErrDependencyVariable, "PGOPTIONS")
	if _, err := loadEnv(with(map[string]string{"PGOPTIONS": ""})); err != nil {
		t.Errorf("PGOPTIONS set to empty was refused: %v", err)
	}
	_, err = loadEnv(with(map[string]string{"PGTZ": "UTC", "PGHOST": "elsewhere"}))
	refused(t, "two set", err, ErrDependencyVariable, "PGHOST")
	for _, name := range []string{"GODEBUG", "ANTHROPIC_BASE_URL"} {
		if _, err := loadEnv(with(map[string]string{name: "set"})); err != nil {
			t.Errorf("%s set was refused: %v", name, err)
		}
	}
}

func TestAnUnknownVariableIsRefused(t *testing.T) {
	const value = "UNKNOWN-VARIABLE-VALUE"
	for _, name := range []string{"INSTANCE_BREAK_PROMPT", "INSTANCE_RISK_LEVEL", "INSTANCE_", "INSTANCE_ADDRESS", "INSTANCE_REQUIRE_DB"} {
		_, err := loadEnv(with(map[string]string{name: value}))
		refused(t, name, err, ErrUnknownVariable, name)
		if err != nil && strings.Contains(err.Error(), value) {
			t.Errorf("%s: the error quotes the value: %v", name, err)
		}
		for _, blank := range []string{"", "  \t"} {
			if _, err := loadEnv(with(map[string]string{name: blank})); err != nil {
				t.Errorf("%s set to %q was refused: %v", name, blank, err)
			}
		}
	}
	_, err := loadEnv(with(map[string]string{"INSTANCE_ZZ": value, "INSTANCE_AA": value, "INSTANCE_MM": value}))
	refused(t, "three set", err, ErrUnknownVariable, "INSTANCE_AA")

	// It is asked after the two refusals that hold a dependency and a credential.
	_, err = loadEnv(with(map[string]string{"INSTANCE_AA": value, "PGHOST": "elsewhere"}))
	refused(t, "beside a dependency's", err, ErrDependencyVariable, "PGHOST")
	_, err = loadEnv(with(map[string]string{"INSTANCE_AA": "postgres://someone@localhost/app"}))
	refused(t, "holding a credential", err, ErrCredentialURL, "INSTANCE_AA")

	// Every name of both tables is known, whatever it holds.
	n := Variables()
	for _, name := range append(append([]string(nil), n.Instance...), n.Migrator...) {
		if _, err := loadEnv(with(map[string]string{name: value})); errors.Is(err, ErrUnknownVariable) {
			t.Errorf("%s is in a table and was refused as unknown", name)
		}
	}
	// A name without the prefix is not the instance's to read.
	for _, name := range []string{"PORT", "RAILWAY_X", "MY_INSTANCE_X", "instance_x", "INSTANCEX"} {
		if _, err := loadEnv(with(map[string]string{name: value})); err != nil {
			t.Errorf("%s was refused: %v", name, err)
		}
	}
	// The migrator holds nothing of the floor's, and reads its own table alone.
	if _, err := loadMigrator(lookup(map[string]string{"DATABASE_URL": "postgres://someone@localhost/app", "INSTANCE_SECRET": testSecret, "INSTANCE_AA": value})); err != nil {
		t.Errorf("the migrator refused a variable it does not know: %v", err)
	}
}

// refusedScopeWords are the words no variable or field may carry.
var refusedScopeWords = []string{"TENANT", "TENANTS", "TENANCY", "ORG", "ORGS", "ORGANISATION", "ORGANIZATION"}

func TestNoConfigurationKeyCarriesATenantScope(t *testing.T) {
	check := func(where string, words []string) {
		for _, w := range words {
			for _, bad := range refusedScopeWords {
				if strings.EqualFold(w, bad) {
					t.Errorf("%s carries the scope word %q", where, w)
				}
			}
		}
	}
	for _, v := range variables {
		check("variable "+v.name, strings.Split(v.name, "_"))
	}
	for _, v := range migratorVariables {
		check("variable "+v.name, strings.Split(v.name, "_"))
	}
	var walk func(prefix string, typ reflect.Type)
	walk = func(prefix string, typ reflect.Type) {
		check("type "+typ.Name(), camelWords(typ.Name()))
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			check("field "+prefix+f.Name, camelWords(f.Name))
			if f.Type.Kind() == reflect.Struct {
				walk(prefix+f.Name+".", f.Type)
			}
		}
	}
	walk("", reflect.TypeOf(Config{}))
	walk("", reflect.TypeOf(MigratorConfig{}))
}

// TestNoConfigurationKeySetsTheBuildIdentity: the linker alone sets the instance's build
// identity (AD-13). A variable that could would let a deploy claim code CI never ran.
func TestNoConfigurationKeySetsTheBuildIdentity(t *testing.T) {
	named := func(name string) bool {
		return strings.Contains(strings.ToUpper(name), "BUILD") || strings.Contains(strings.ToUpper(name), "IDENTITY")
	}
	var names []string
	for _, v := range variables {
		names = append(names, v.name)
	}
	for _, v := range migratorVariables {
		names = append(names, v.name)
	}
	for _, name := range names {
		if named(name) {
			t.Errorf("the variable %s names the build identity, which only the linker sets", name)
		}
	}
	for _, typ := range []reflect.Type{reflect.TypeOf(Config{}), reflect.TypeOf(MigratorConfig{})} {
		for i := 0; i < typ.NumField(); i++ {
			if named(typ.Field(i).Name) {
				t.Errorf("%s.%s names the build identity, which only the linker sets", typ.Name(), typ.Field(i).Name)
			}
		}
	}
	if len(names) < 10 {
		t.Errorf("read %d variables: the tables were not read", len(names))
	}
	for _, name := range []string{"INSTANCE_BUILD_IDENTITY", "INSTANCE_BUILD", "INSTANCE_IDENTITY"} {
		if !named(name) {
			t.Errorf("control: %s was not seen", name)
		}
	}
}

func camelWords(s string) []string {
	var out []string
	start := 0
	runes := []rune(s)
	for i := 1; i < len(runes); i++ {
		if unicode.IsUpper(runes[i]) && !unicode.IsUpper(runes[i-1]) {
			out = append(out, string(runes[start:i]))
			start = i
		}
	}
	return append(out, string(runes[start:]))
}

// supplierDomainShape is how the refusal reads an entry: a lower-case ASCII host name of two
// labels or more, with no scheme, port, wildcard, or leading or trailing dot. An entry
// written any other way would match nothing.
var supplierDomainShape = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

func TestTheSupplierListIsWrittenAsTheRefusalReadsIt(t *testing.T) {
	if !supplierDomainShape.MatchString("supplier.test") {
		t.Fatal("the shape refuses a plain domain")
	}
	for _, bad := range []string{".supplier.test", "*.supplier.test", "Supplier.test", "supplier.test.",
		"https://supplier.test", "supplier.test:443", "\uff53upplier.test", "supplier"} {
		if supplierDomainShape.MatchString(bad) {
			t.Errorf("the shape admits %q", bad)
		}
	}
	for _, d := range SupplierDomains() {
		if !supplierDomainShape.MatchString(d) {
			t.Errorf("the supplier list holds %q, which the refusal would never match", d)
		}
	}
	t.Logf("the supplier list holds %d domains", len(SupplierDomains()))
}

// console is a configured console's smallest environment.
func console(overrides map[string]string) map[string]string {
	env := with(map[string]string{
		"INSTANCE_CONSOLE_ORIGIN": "https://console.example.test",
		"INSTANCE_OPERATOR_EMAIL": "Operator@Example.test",
		"INSTANCE_MAIL_HOST":      "relay.example.test",
		"INSTANCE_MAIL_FROM":      "console@example.test",
	})
	for k, v := range overrides {
		if v == "" {
			delete(env, k)
			continue
		}
		env[k] = v
	}
	return env
}

func TestTheConsoleGroup(t *testing.T) {
	t.Run("unset origin needs nothing else", func(t *testing.T) {
		c, err := loadEnv(base())
		if err != nil {
			t.Fatal(err)
		}
		if c.Console.Enabled() {
			t.Fatal("a console is enabled with no origin")
		}
	})
	t.Run("set origin", func(t *testing.T) {
		c, err := loadEnv(console(nil))
		if err != nil {
			t.Fatal(err)
		}
		want := ConsoleConfig{
			Origin: "https://console.example.test", Host: "console.example.test", RPID: "console.example.test",
			OperatorEmail: "operator@example.test",
			Mail:          MailConfig{Host: "relay.example.test", Port: 587, TLS: "starttls", From: "console@example.test"},
		}
		if !reflect.DeepEqual(c.Console, want) {
			t.Fatalf("console:\n got %+v\nwant %+v", c.Console, want)
		}
	})
	for _, name := range []string{"INSTANCE_OPERATOR_EMAIL", "INSTANCE_MAIL_HOST", "INSTANCE_MAIL_FROM"} {
		t.Run(name+" is required", func(t *testing.T) {
			_, err := loadEnv(console(map[string]string{name: ""}))
			refused(t, name+" unset", err, ErrMissing, name)
		})
	}
	t.Run("a username needs a password", func(t *testing.T) {
		_, err := loadEnv(console(map[string]string{"INSTANCE_MAIL_USERNAME": "u"}))
		refused(t, "username alone", err, ErrInvalid, "INSTANCE_MAIL_PASSWORD")
		_, err = loadEnv(console(map[string]string{"INSTANCE_MAIL_PASSWORD": "p"}))
		refused(t, "password alone", err, ErrInvalid, "INSTANCE_MAIL_PASSWORD")
		c, err := loadEnv(console(map[string]string{"INSTANCE_MAIL_USERNAME": "u", "INSTANCE_MAIL_PASSWORD": "p"}))
		if err != nil || c.Console.Mail.Username != "u" || c.Console.Mail.Password != "p" {
			t.Fatalf("both set: %+v %v", c.Console.Mail, err)
		}
	})
	t.Run("the origin", func(t *testing.T) {
		for _, v := range []string{
			"http://console.example.test", "http://127.0.0.1:8080", "https://127.0.0.1", "https://[::1]",
			"https://console.example.test/console", "https://console.example.test?x", "https://console.example.test#x",
			"https://u@console.example.test", "https://console.example.test:0", "https://consolé.example.test", "console.example.test",
			"https://console.example.test:", "https://console.example.test:0443", "https://console.example.test.",
		} {
			_, err := loadEnv(console(map[string]string{"INSTANCE_CONSOLE_ORIGIN": v}))
			refused(t, v, err, ErrInvalid, "INSTANCE_CONSOLE_ORIGIN")
		}
		for v, want := range map[string][3]string{
			"http://localhost:5173":              {"http://localhost:5173", "localhost:5173", "localhost"},
			"https://Console.Example.test:8443/": {"https://console.example.test:8443", "console.example.test:8443", "console.example.test"},
			// A browser sends neither the scheme's default port nor an uppercase host.
			"https://console.example.test:443": {"https://console.example.test", "console.example.test", "console.example.test"},
			"http://localhost:80":              {"http://localhost", "localhost", "localhost"},
		} {
			c, err := loadEnv(console(map[string]string{"INSTANCE_CONSOLE_ORIGIN": v}))
			if err != nil {
				t.Errorf("%s refused: %v", v, err)
				continue
			}
			if got := [3]string{c.Console.Origin, c.Console.Host, c.Console.RPID}; got != want {
				t.Errorf("%s: got %q, want %q", v, got, want)
			}
		}
	})
	t.Run("the relay joins the allow-list", func(t *testing.T) {
		c, err := loadEnv(console(map[string]string{"INSTANCE_MAIL_HOST": "Relay.Example.test."}))
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"api.anthropic.com", "relay.example.test"}; !reflect.DeepEqual(c.AllowList, want) {
			t.Fatalf("AllowList = %q, want %q", c.AllowList, want)
		}
	})
	t.Run("a supplier relay is refused", func(t *testing.T) {
		env := console(map[string]string{"INSTANCE_MAIL_HOST": "mail.supplier.test"})
		_, err := load(lookup(env), environ(env), []string{"supplier.test"})
		refused(t, "mail.supplier.test", err, ErrSupplierHost, "INSTANCE_MAIL_HOST")
	})
}

func TestVariablesNamesTheTables(t *testing.T) {
	n := Variables()
	if len(n.Instance) != len(variables) || len(n.Migrator) != len(migratorVariables) || len(n.Refused) != len(dependencyVariables) {
		t.Fatalf("Variables() = %d, %d, %d names, want the tables' %d, %d, %d",
			len(n.Instance), len(n.Migrator), len(n.Refused), len(variables), len(migratorVariables), len(dependencyVariables))
	}
	for _, c := range []struct {
		list []string
		want []string
	}{
		{n.InstanceRequired, []string{"INSTANCE_DATABASE_URL", "INSTANCE_SECRET", "INSTANCE_VENDOR_API_KEY"}},
		{n.ConsoleRequired, []string{"INSTANCE_CONSOLE_ORIGIN", "INSTANCE_OPERATOR_EMAIL", "INSTANCE_MAIL_HOST", "INSTANCE_MAIL_FROM"}},
		{n.MigratorRequired, []string{"DATABASE_URL", "INSTANCE_SECRET"}},
	} {
		if strings.Join(c.list, " ") != strings.Join(c.want, " ") {
			t.Errorf("a required set is %q, want %q", c.list, c.want)
		}
	}
	n.Instance[0] = "CHANGED"
	if Variables().Instance[0] == "CHANGED" {
		t.Error("Variables() shares its slices with the table")
	}
}

func TestTheCoachModelsWindow(t *testing.T) {
	if tokens, known := (ModelConfig{CoachModel: DefaultCoachModel}).CoachWindow(); tokens != 1_000_000 || !known {
		t.Errorf("the default model's window is %d, known %v; want a million, known", tokens, known)
	}
	for _, model := range []string{"claude-next", "", DefaultCoachModel + "-x"} {
		if tokens, known := (ModelConfig{CoachModel: model}).CoachWindow(); tokens != 200_000 || known {
			t.Errorf("%q has a window of %d, known %v; want the smallest, not known", model, tokens, known)
		}
	}
}
