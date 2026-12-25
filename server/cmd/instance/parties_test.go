package main

import (
	"slices"
	"testing"

	"mentor.example/server/config"
	"mentor.example/server/core"
)

func TestThePartiesInUse(t *testing.T) {
	model := core.Party{Role: "model_vendor", Vendor: "anthropic", Host: "api.anthropic.com"}
	relay := core.Party{Role: "mail_relay", Host: "smtp.mail.example"}
	withConsole := map[string]string{
		"INSTANCE_CONSOLE_ORIGIN": consoleOrigin, "INSTANCE_OPERATOR_EMAIL": "operator@example.test",
		"INSTANCE_MAIL_HOST": "SMTP.Mail.example.", "INSTANCE_MAIL_FROM": "mentor@example.test",
	}
	for _, c := range []struct {
		name string
		env  map[string]string
		want []core.Party
	}{
		{"the defaults with a console", withConsole, []core.Party{model, relay}},
		{"the defaults without one", nil, []core.Party{model}},
		{"an endpoint of the operator's own", map[string]string{"INSTANCE_VENDOR_ENDPOINT": "https://Models.Example.:8443/v1"},
			[]core.Party{{Role: "model_vendor", Vendor: "anthropic", Host: "models.example"}}},
		{"an endpoint by number", map[string]string{"INSTANCE_VENDOR_ENDPOINT": "https://192.0.2.7"},
			[]core.Party{{Role: "model_vendor", Vendor: "anthropic", Host: "192.0.2.7"}}},
		{"a voice endpoint", map[string]string{"INSTANCE_TTS_ENDPOINT": "https://a--b.gpu.example/v1"},
			[]core.Party{model, {Role: "gpu_host", Host: "a--b.gpu.example"}}},
		{"a voice endpoint on this machine", map[string]string{"INSTANCE_TTS_ENDPOINT": "http://localhost:9000"}, []core.Party{model}},
		{"the same by number", map[string]string{"INSTANCE_TTS_ENDPOINT": "http://127.0.0.1:9000"}, []core.Party{model}},
		{"the same in the new form", map[string]string{"INSTANCE_TTS_ENDPOINT": "http://[::1]:9000"}, []core.Party{model}},
	} {
		t.Run(c.name, func(t *testing.T) {
			onlyOwnVariables(t)
			env := map[string]string{
				"INSTANCE_DATABASE_URL": "postgres://localhost:5432/app",
				"INSTANCE_SECRET":       "PARTIES-TEST-A-0001-xxxxxxxxxxxxxxxxxxxx", "INSTANCE_VENDOR_API_KEY": "placeholder-credential",
			}
			for name, v := range c.env {
				env[name] = v
			}
			for name, v := range env {
				t.Setenv(name, v)
			}
			cfg, err := config.Load()
			if err != nil {
				t.Fatal(err)
			}
			got := partiesInUse(cfg)
			if !slices.Equal(got, c.want) {
				t.Errorf("the parties are %+v, want %+v", got, c.want)
			}
			for _, p := range got {
				if !slices.Contains(cfg.AllowList, p.Host) {
					t.Errorf("%s is not on the allow-list %v", p.Host, cfg.AllowList)
				}
			}
		})
	}
}
