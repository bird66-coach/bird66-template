package config

import (
	"strings"
	"testing"
)

func TestTheAppOrigin(t *testing.T) {
	const name = "INSTANCE_APP_ORIGIN"
	app := func(v string) map[string]string { return console(map[string]string{name: v}) }

	c, err := loadEnv(console(nil))
	if err != nil || c.App.Enabled() {
		t.Fatalf("unset: %+v, %v; want no app and no error", c.App, err)
	}
	for v, want := range map[string][3]string{
		"https://App.Example.test/":      {"https://app.example.test", "app.example.test", "app.example.test"},
		"https://app.example.test:443":   {"https://app.example.test", "app.example.test", "app.example.test"},
		"https://app.example.test:8443":  {"https://app.example.test:8443", "app.example.test:8443", "app.example.test"},
		"http://localhost:8080":          {"http://localhost:8080", "localhost:8080", "localhost"},
		"http://app.localhost:8080":      {"http://app.localhost:8080", "app.localhost:8080", "app.localhost"},
		"http://one.app.localhost:80":    {"http://one.app.localhost", "one.app.localhost", "one.app.localhost"},
		"https://app.localhost":          {"https://app.localhost", "app.localhost", "app.localhost"},
		"https://xconsole.example.test":  {"https://xconsole.example.test", "xconsole.example.test", "xconsole.example.test"},
		"https://a.console.example.test": {"https://a.console.example.test", "a.console.example.test", "a.console.example.test"},
	} {
		c, err := loadEnv(app(v))
		if err != nil {
			t.Errorf("%s refused: %v", v, err)
			continue
		}
		if got := [3]string{c.App.Origin, c.App.Host, c.App.RPID}; got != want {
			t.Errorf("%s: got %q, want %q", v, got, want)
		}
	}
	for _, v := range []string{
		"http://app.example.test", "http://localhost.example.test", "http://notlocalhost", "http://127.0.0.1:8080", "https://[::1]",
		"https://app.example.test/app", "https://app.example.test?x", "https://app.example.test#x", "https://u@app.example.test",
		"https://app.example.test:0", "https://app.example.test:", "https://app.example.test.", "https://äpp.example.test", "app.example.test",
		// No relying-party ID: one label, a last label that is a number, a label or a name too long.
		"https://intranet", "https://app.host.1", "https://app.host.0x1f", "https://app.host.08", "https://app.host.99999999999999999999",
		"https://" + strings.Repeat("a", 64) + ".example.test",
		"https://" + strings.Repeat(strings.Repeat("a", 60)+".", 4) + "example.test",
		// The console's own host name, on its port and on any other: cookies ignore ports.
		"https://console.example.test", "https://console.example.test:8443", "https://CONSOLE.example.test:9",
	} {
		_, err := loadEnv(app(v))
		refused(t, v, err, ErrInvalid, name)
	}

	_, err = loadEnv(with(map[string]string{name: "https://app.example.test"}))
	refused(t, "an app with no console", err, ErrMissing, "INSTANCE_CONSOLE_ORIGIN")

	for _, v := range []string{"https://supplier.test", "https://app.supplier.test", "https://app.Supplier.test:8443"} {
		env := app(v)
		_, err := load(lookup(env), environ(env), []string{"Supplier.test"})
		refused(t, v, err, ErrSupplierHost, name)
	}
	env := app("https://notsupplier.test")
	if _, err := load(lookup(env), environ(env), []string{"supplier.test"}); err != nil {
		t.Errorf("https://notsupplier.test refused: %v", err)
	}

	// An origin is not an outbound host.
	c, err = loadEnv(app("https://app.example.test"))
	if err != nil || strings.Contains(strings.Join(c.AllowList, " "), "app.example.test") {
		t.Errorf("the app's origin joined the allow-list: %q, %v", c.AllowList, err)
	}
}

func TestTheClientIPHeader(t *testing.T) {
	const name = "INSTANCE_CLIENT_IP_HEADER"
	for _, v := range []string{"", "X-Real-IP", "cf-connecting-ip", strings.Repeat("a", 64)} {
		c, err := loadEnv(with(map[string]string{name: v}))
		if err != nil || c.App.ClientIPHeader != v {
			t.Errorf("%q: %q, %v", v, c.App.ClientIPHeader, err)
		}
	}
	for _, v := range []string{"X Real IP", "X-Real-IP:", "X_Real_IP", "X-Real-IP,X-Forwarded-For", strings.Repeat("a", 65)} {
		_, err := loadEnv(with(map[string]string{name: v}))
		refused(t, v, err, ErrInvalid, name)
	}
}
