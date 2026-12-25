package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	"mentor.example/server/identity/operator"
	"mentor.example/server/infra/extract"
	"mentor.example/server/infra/mail"
	"mentor.example/server/storage/console"
	storeop "mentor.example/server/storage/operator"
	"mentor.example/server/storage/roles"
	"mentor.example/server/transport"
	consolehttp "mentor.example/server/transport/console"
	"mentor.example/server/transport/surface"
)

// consoleDoor is the operator's door as the console's routes use it. transport/console keeps
// the interface to itself, so the command names the method set too.
type consoleDoor interface {
	State(ctx context.Context) (operator.State, error)
	SendCode(ctx context.Context) error
	VerifyCode(code string) (string, error)
	TicketLive(ticket string) bool
	BeginRegistration(ctx context.Context, ticket string) (json.RawMessage, string, error)
	FinishRegistration(ctx context.Context, ticket, ceremony string, body []byte) (string, error)
	BeginSignIn() (json.RawMessage, string, error)
	FinishSignIn(ctx context.Context, ceremony string, body []byte) (string, error)
	Session(id string) (string, bool)
	SignOut(id string)
}

// newRelay builds the client of the mail relay, which both doors send their codes by, or
// returns nil when no console is configured: an app is refused without one.
func newRelay(cfg config.Config) (*mail.Relay, error) {
	if !cfg.Console.Enabled() {
		return nil, nil
	}
	m := cfg.Console.Mail
	return mail.New(mail.Settings{
		Host: m.Host, Port: m.Port, TLS: m.TLS, Username: m.Username, Password: m.Password,
		From: m.From, HELO: cfg.Console.RPID, Timeout: 15 * time.Second,
	})
}

// newDoor builds the operator's door, whose code goes out by send, or returns nil when no
// console is configured.
func newDoor(cfg config.Config, pools *roles.Pools, send operator.Sender) (consoleDoor, error) {
	if !cfg.Console.Enabled() {
		return nil, nil
	}
	door, err := operator.New(storeop.New(pools.DB(roles.Identity)), send, operator.Settings{
		RPID: cfg.Console.RPID, Origin: cfg.Console.Origin, OperatorEmail: cfg.Console.OperatorEmail,
	})
	if err != nil {
		return nil, err
	}
	return door, nil
}

// routes returns the root handler: the member surfaces' routes, the app's among them when
// there is one, and, when there is a door, the console's own origin split off to the
// console's. The probes answer on both. The write
// path is built here, once, over the console store; lexicon is asked at every save.
//
// The member surfaces read what the publisher serves, and nothing else sets it: a draft
// never reaches one.
func routes(cfg config.Config, door consoleDoor, members *memberSide, store *console.Store, ps *packState,
	lexicon func() *core.CompiledLexicon, pub publishing, voiceConfigured bool, ready func() error,
	now func() time.Time, log *slog.Logger) http.Handler {
	surfaces := http.NewServeMux()
	transport.Health(surfaces, ready)
	transport.Theme(surfaces, pub.publisher.Served)
	mountMember(surfaces, cfg, members, log)
	if door == nil {
		log.Info("console not configured")
		return surfaces
	}
	write, inUse := app.NewWriter(store, lexicon, ps.verified, now,
		app.DocumentSettings{Extract: extract.Text, Random: rand.Reader}), partiesInUse(cfg)
	write.ServedAt(app.HostSettings{AppOrigin: cfg.App.Origin, ConsoleOrigin: cfg.Console.Origin, Supplier: config.SupplierHost})
	mux := http.NewServeMux()
	transport.Health(mux, ready)
	consolehttp.Register(mux, consolehttp.Settings{
		Host: cfg.Console.Host, Origin: cfg.Console.Origin, Door: door, Log: log,
		Overview: overviewOf(ps, voiceConfigured, pub.publisher.State, pub.publisher.Served.Current, write.DraftCeiling, members.signUpState(cfg)),
		Write:    write,
		Publish:  pub.publisher, Connect: pub.connector,
		Processors: func(ctx context.Context) (app.Processors, error) {
			return write.Processors(ctx, inUse, pub.publisher.Served)
		},
		Hosts:  func(ctx context.Context) (app.Hosts, error) { return write.Hosts(ctx, pub.publisher.Served) },
		SignIn: members.signIn(cfg),
	})
	log.Info("console mounted")
	return split(cfg.Console.Host, cfg.Console.Origin, mux, surfaces)
}

// split sends a request for the console's host to console and every other to app. It hands
// on the same request, so the access log around it still reads the matched route.
func split(consoleHost, consoleOrigin string, console, app http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if surface.HostMatches(r.Host, consoleHost, consoleOrigin) {
			console.ServeHTTP(w, r)
			return
		}
		app.ServeHTTP(w, r)
	})
}

// signUpState is the retention period, 0 while it is not set, and what sign-up waits for, nil
// where there is no app.
type signUpState struct {
	days    int
	missing func() []string
}

// overviewOf is the Overview's state: the pack this process loaded, or why it was refused;
// whether a GPU is configured; that no member session can start, since no session route is
// mounted; where publishing stands; the spend ceiling, the one in force beside the draft's; and
// whether anybody new may sign up. Only what is served is in force.
func overviewOf(ps *packState, voiceConfigured bool, state func(context.Context) (app.PublishState, error),
	served func() (app.Snapshot, bool), draftCeiling func(context.Context) (int, error), signUp signUpState) func(context.Context) consolehttp.Overview {
	return func(ctx context.Context) consolehttp.Overview {
		o := consolehttp.Overview{GPU: consolehttp.GPU{Configured: voiceConfigured}, Sessions: "unavailable"}
		if ps.err != nil {
			o.Pack = consolehttp.Pack{State: "refused", Reason: reasonOf(ps.err)}
		} else {
			o.Pack = consolehttp.Pack{State: "verified", Version: ps.pack.Version, Hash: ps.pack.Hash, Draft: ps.pack.Draft}
		}
		if st, err := state(ctx); err == nil {
			o.Publishing = consolehttp.Publishing{Known: true, Gate: st.Gate, Page: st.GatePage, Served: st.Served, Unserved: st.Unserved}
		}
		if s, ok := served(); ok {
			o.Ceiling.Served = &s.Limits.SpendCeilingUSD
		}
		if usd, err := draftCeiling(ctx); err == nil {
			o.Ceiling.Draft = &usd
		}
		o.ConsentRetentionDays = signUp.days
		if signUp.missing != nil {
			missing := signUp.missing()
			o.SignUp = &consolehttp.SignUp{Open: len(missing) == 0, Missing: append([]string{}, missing...)}
		}
		return o
	}
}
