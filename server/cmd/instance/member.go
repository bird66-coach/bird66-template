package main

import (
	"log/slog"
	"net/http"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/identity/member"
	storemember "mentor.example/server/storage/member"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
	memberhttp "mentor.example/server/transport/member"
)

// newMembers builds the members' door, or returns nil when no app is configured. A code goes
// out by the console's relay. Sign-in is open while the snapshot being served holds a
// complete record of that relay's terms (AD-16), which is asked at every sign-in.
func newMembers(cfg config.Config, pools *roles.Pools, secrets secret.Secrets, send member.Sender,
	served *app.Served, ready func() error, now func() time.Time, log *slog.Logger) (*member.Service, error) {
	if !cfg.App.Enabled() {
		return nil, nil
	}
	return member.New(storemember.New(pools.DB(roles.Identity), secrets), send, member.Settings{
		Origin: cfg.App.Origin, RPID: cfg.App.RPID, Ready: ready, Log: log, Now: now,
		Open: func() bool {
			may, _ := served.MayServe(relayParty(cfg))
			return may
		},
	})
}

// mountMember adds the member app's routes to mux when there is an app.
func mountMember(mux *http.ServeMux, cfg config.Config, members *member.Service, log *slog.Logger) {
	if members == nil {
		log.Info("member app not configured")
		return
	}
	memberhttp.Register(mux, memberhttp.Settings{
		Host: cfg.App.Host, Origin: cfg.App.Origin, ClientIPHeader: cfg.App.ClientIPHeader, Door: members, Log: log,
	})
	log.Info("member app mounted")
}
