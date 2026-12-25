package main

import (
	"net/url"
	"strings"

	"mentor.example/server/config"
	"mentor.example/server/core"
)

// partiesInUse is every vendor and processor the configuration has this instance reach, by
// the hosts the allow-list is made from: the model vendor; the GPU host, when a voice service
// is set that is not on this machine; and the mail relay, when there is a console. A voice
// service in the operator's own hosting account is among them: a host name does not say
// whose account it is in.
func partiesInUse(cfg config.Config) []core.Party {
	parties := []core.Party{{Role: core.RoleModelVendor, Vendor: cfg.Model.Vendor, Host: hostName(cfg.Model.BaseURL())}}
	if cfg.Voice.Endpoint != "" {
		switch host := hostName(cfg.Voice.Endpoint); host {
		case "localhost", "127.0.0.1", "::1":
		default:
			parties = append(parties, core.Party{Role: core.RoleGPUHost, Host: host})
		}
	}
	if cfg.Console.Enabled() {
		parties = append(parties, relayParty(cfg))
	}
	return parties
}

// modelParty is the model vendor among the parties in use, which there always is.
func modelParty(cfg config.Config) core.Party {
	for _, p := range partiesInUse(cfg) {
		if p.Role == core.RoleModelVendor {
			return p
		}
	}
	return core.Party{}
}

// relayParty is the mail relay, which carries the operator's codes and the members'.
func relayParty(cfg config.Config) core.Party {
	return core.Party{Role: core.RoleMailRelay, Host: cfg.Console.Mail.Host}
}

// hostName is an endpoint's host as the allow-list holds it: in lower case, with no port and
// no trailing dot. The configuration has already refused an address that does not parse.
func hostName(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
}
