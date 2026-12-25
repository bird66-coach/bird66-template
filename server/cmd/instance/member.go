package main

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	"mentor.example/server/identity"
	"mentor.example/server/identity/federation"
	"mentor.example/server/identity/member"
	"mentor.example/server/identity/provider"
	storemember "mentor.example/server/storage/member"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
	consolehttp "mentor.example/server/transport/console"
	memberhttp "mentor.example/server/transport/member"
)

// newMembers builds the members' door, or returns nil when no app is configured. A code goes
// out by the console's relay. Sign-in is open while the snapshot being served holds a
// complete record of that relay's terms (AD-16), which is asked at every sign-in.
//
// With it come the instance as the identity provider of the operator's platforms, and the
// operator's own provider. Each serves while the served snapshot holds a complete record of
// it, which is asked every time. And with it comes the front door, which says too whether
// anybody new may sign up.
func newMembers(cfg config.Config, pools *roles.Pools, secrets secret.Secrets, send member.Sender,
	served *app.Served, ready func() error, now func() time.Time, log *slog.Logger) (*memberSide, error) {
	if !cfg.App.Enabled() {
		return nil, nil
	}
	store := storemember.New(pools.DB(roles.Identity), secrets)
	presses := identity.NewLimiter(identity.Rule{Max: app.MaxFrontDoorWrites, Window: app.FrontDoorWindow})
	front := app.NewFrontDoor(app.FrontDoorSettings{
		Served: served, Store: store, RetentionDays: cfg.ConsentRetentionDays, Now: now, NewID: identity.NewID,
		Allow: func(id core.MemberID, at time.Time) bool { return presses.Allow(string(id), at) },
	})
	members, err := member.New(store, send, member.Settings{
		Origin: cfg.App.Origin, RPID: cfg.App.RPID, Ready: ready, Log: log, Now: now,
		Open: func() bool {
			may, _ := served.MayServe(relayParty(cfg))
			return may
		},
		SignUpOpen: func() bool { return len(front.Missing()) == 0 },
	})
	if err != nil {
		return nil, err
	}
	platforms, err := provider.New(store, provider.NewKeys(store, log, now), provider.Settings{
		Origin: cfg.App.Origin, Ready: ready, Log: log, Now: now, Subject: core.PairwiseSubject,
		Platforms: func() []provider.Platform {
			var out []provider.Platform
			for _, c := range served.Platforms() {
				out = append(out, provider.Platform{
					ClientID: c.ClientID, Name: c.DisplayName, SecretSHA256: c.SecretSHA256, RedirectURIs: c.RedirectURIs,
					Open: served.PlatformMayServe(c),
				})
			}
			return out
		},
	})
	if err != nil {
		return nil, err
	}
	side := &memberSide{Service: members, front: front, platforms: platforms, served: served, base: cfg.AllowList, listed: cfg.AllowList, log: log}
	side.provider = federation.New(federation.Settings{
		ReturnURL: cfg.App.Origin + memberhttp.ReturnPath, ClientSecret: cfg.FederationClientSecret, Ready: ready, Log: log, Now: now,
		Provider: func() (federation.Provider, bool) {
			f, there := served.Provider()
			may, _ := served.MayServe(f.Party())
			return federation.Provider{Issuer: f.Issuer, ClientID: f.ClientID, Open: there && may}, there
		},
		Address:  providerAddress(cfg),
		Outbound: side.outbound,
		Read:     func() { side.outbound() },
	})
	return side, nil
}

// providerAddress holds an address of the operator's provider to the rule a save holds its
// issuer to: its form, and that its host is neither the supplier's nor this instance's own.
func providerAddress(cfg config.Config) func(uri string) bool {
	local := strings.HasPrefix(cfg.App.Origin, "http://")
	return func(uri string) bool {
		host := core.AddressHost(uri)
		return core.Address(uri, local) == nil && !config.SupplierHost(host) &&
			host != core.AddressHost(cfg.App.Origin) && host != core.AddressHost(cfg.Console.Origin)
	}
}

// memberSide is what the app's routes stand on, and the hosts the instance may call, which
// the served snapshot and the provider's document change (AD-4).
type memberSide struct {
	*member.Service
	front     *app.FrontDoor
	platforms *provider.Service
	provider  *federation.Service
	served    *app.Served
	base      []string // the hosts the configuration names
	log       *slog.Logger

	mu     sync.Mutex
	listed []string // the list as the log last said it

	// What the log last said of sign-up: whether it has said anything, of which snapshot, and
	// what was missing. The publishing loop alone reads and writes them.
	said    bool
	saidOf  string
	missing []string
}

// saySignUp writes whether anybody new may sign up, and what that waits for: at the first
// look, and at each change of the snapshot served or of what is missing.
func (s *memberSide) saySignUp() {
	snap, _ := s.served.Current()
	missing := s.front.Missing()
	if s.said && snap.RevisionID == s.saidOf && slices.Equal(missing, s.missing) {
		return
	}
	s.said, s.saidOf, s.missing = true, snap.RevisionID, missing
	if len(missing) > 0 {
		s.log.Info("member sign-up closed", "missing", missing)
		return
	}
	s.log.Info("member sign-up open")
}

// signUpState is what the Overview shows of sign-up. The period is a variable, so it is shown
// where there is no app too.
func (s *memberSide) signUpState(cfg config.Config) signUpState {
	state := signUpState{days: cfg.ConsentRetentionDays}
	if s != nil {
		state.missing = s.front.Missing
	}
	return state
}

// outbound is the hosts the instance may call now, worked out at each question, so that a
// snapshot served a moment ago is in it. The log says each new list once.
func (s *memberSide) outbound() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, err := config.OutboundHosts(s.base, slices.Concat(s.served.Hosts(), s.provider.Hosts()))
	if err != nil {
		// The write path refuses a supplier's host and so does the document's reader: a file
		// written past both gets the configured hosts alone.
		list = s.base
	}
	if !slices.Equal(list, s.listed) {
		s.listed = list
		s.log.Info("outbound hosts", "hosts", list)
	}
	return list
}

// follow takes up what is served now: whether sign-up is open, the list, and the provider's
// document when it is due.
func (s *memberSide) follow(ctx context.Context) {
	s.saySignUp()
	s.outbound()
	s.provider.Look(ctx)
}

// providerName is the name of the operator's provider in its served record, or empty when
// nobody may sign in through it.
func (s *memberSide) providerName() string {
	f, there := s.served.Provider()
	if may, _ := s.served.MayServe(f.Party()); !there || !may {
		return ""
	}
	return s.served.TermsName(f.Party())
}

// mountMember adds the member app's routes to mux when there is an app.
func mountMember(mux *http.ServeMux, cfg config.Config, members *memberSide, log *slog.Logger) {
	if members == nil {
		log.Info("member app not configured")
		return
	}
	memberhttp.Register(mux, memberhttp.Settings{
		Host: cfg.App.Host, Origin: cfg.App.Origin, ClientIPHeader: cfg.App.ClientIPHeader, Door: members, Log: log,
		Platforms: members.platforms, Provider: members.provider, ProviderName: members.providerName,
		FrontDoor: members.front, Notice: members.served.PrivacyNotice,
	})
	log.Info("member app mounted")
}

// signIn is what the console's Sign-in and hosts tab reads and turns, nil where there is no
// app.
func (s *memberSide) signIn(cfg config.Config) *consolehttp.SignIn {
	if s == nil {
		return nil
	}
	return &consolehttp.SignIn{
		IDToken: s.platforms.Keys, Members: s.Keys,
		Document: func() (asked, answered bool, hosts []string) {
			st := s.provider.Status()
			return st.Asked, st.Answered, st.Hosts
		},
		ReturnAddress: cfg.App.Origin + memberhttp.ReturnPath, SecretSet: cfg.FederationClientSecret != "",
	}
}
