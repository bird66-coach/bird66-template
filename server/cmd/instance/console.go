package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"mentor.example/server/config"
	"mentor.example/server/identity/operator"
	"mentor.example/server/infra/mail"
	storeop "mentor.example/server/storage/operator"
	"mentor.example/server/storage/roles"
	"mentor.example/server/transport"
	consolehttp "mentor.example/server/transport/console"
)

// mountConsole returns the root handler: app, unchanged, when no console is configured;
// otherwise a split by host, the console's own origin to the console's routes and every
// other host to app. The probes answer on both.
func mountConsole(cfg config.Config, pools *roles.Pools, ps *packState, voiceConfigured bool,
	app http.Handler, ready func() error, log *slog.Logger) (http.Handler, error) {
	if !cfg.Console.Enabled() {
		log.Info("console not configured")
		return app, nil
	}
	m := cfg.Console.Mail
	relay, err := mail.New(mail.Settings{
		Host: m.Host, Port: m.Port, TLS: m.TLS, Username: m.Username, Password: m.Password,
		From: m.From, HELO: cfg.Console.RPID, Timeout: 15 * time.Second,
	})
	if err != nil {
		return nil, err
	}
	door, err := operator.New(storeop.New(pools.DB(roles.Identity)), relay.Send, operator.Settings{
		RPID: cfg.Console.RPID, Origin: cfg.Console.Origin, OperatorEmail: cfg.Console.OperatorEmail,
	})
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	transport.Health(mux, ready)
	consolehttp.Register(mux, consolehttp.Settings{
		Host: cfg.Console.Host, Origin: cfg.Console.Origin, Door: door, Log: log,
		Overview: overviewOf(ps, voiceConfigured),
	})
	log.Info("console mounted")
	return split(cfg.Console.Host, cfg.Console.Origin, mux, app), nil
}

// split sends a request for the console's host to console and every other to app. It hands
// on the same request, so the access log around it still reads the matched route.
func split(consoleHost, consoleOrigin string, console, app http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if consolehttp.HostMatches(r.Host, consoleHost, consoleOrigin) {
			console.ServeHTTP(w, r)
			return
		}
		app.ServeHTTP(w, r)
	})
}

// overviewOf is the Overview's state: the pack this process loaded, or why it was refused;
// whether a GPU is configured; and that no member session can start, since no session route
// is mounted.
func overviewOf(ps *packState, voiceConfigured bool) func(context.Context) consolehttp.Overview {
	return func(context.Context) consolehttp.Overview {
		o := consolehttp.Overview{GPU: consolehttp.GPU{Configured: voiceConfigured}, Sessions: "unavailable"}
		if ps.err != nil {
			o.Pack = consolehttp.Pack{State: "refused", Reason: reasonOf(ps.err)}
		} else {
			o.Pack = consolehttp.Pack{State: "verified", Version: ps.pack.Version, Hash: ps.pack.Hash, Draft: ps.pack.Draft}
		}
		return o
	}
}
