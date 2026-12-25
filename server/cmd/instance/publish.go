package main

import (
	"context"
	"log/slog"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	"mentor.example/server/infra/github"
	"mentor.example/server/storage/console"
)

// publishing is what the console's Revisions tab stands on and the loop drives.
type publishing struct {
	publisher *app.Publisher
	connector *app.Connector
}

// newPublishing builds the publisher and the connector. There is a GitHub client only when
// an App is configured: an instance without one has nothing to call with. api is the
// address the tests give in GitHub's place. served is what the publisher sets. A publish in
// hand ends when life does.
func newPublishing(life context.Context, ready func() error, cfg config.Config, api string, store *console.Store, ps *packState,
	served *app.Served, lexicon func() *core.CompiledLexicon, identity string, now func() time.Time, log *slog.Logger) publishing {
	if api == "" {
		api = "https://" + config.GitHubAPIHost
	}
	var client *github.Client
	if cfg.GitHub.Enabled() {
		client = github.New(github.Settings{Base: api, Repository: cfg.GitHub.Repository, AppID: cfg.GitHub.AppID, Key: cfg.GitHub.Key(), Now: now})
	}
	return publishing{
		publisher: app.NewPublisher(life, app.PublisherSettings{
			GitHub: client, Repository: cfg.GitHub.Repository, Store: store, Lexicon: lexicon,
			Pack: func() core.Pack { return ps.pack }, Build: identity, Served: served, Ready: ready, Now: now, Log: log,
		}),
		connector: app.NewConnector(app.ConnectorSettings{
			API: api, Repository: cfg.GitHub.Repository, Connected: cfg.GitHub.Enabled(),
			Host: cfg.Console.Host, Origin: cfg.Console.Origin, Now: now, Log: log,
		}),
	}
}

// publishLoop looks at the store and at GitHub: at once when the instance becomes ready,
// then as often as the publisher says, and sooner after a publish. It looks only while the
// instance is ready, which is while it holds the lock, the schema is its own and the pack
// is verified; until then it asks again every retry. It returns when ctx ends, and a look
// in hand ends with it. After each look follow, when there is one, looks at what is served.
func publishLoop(ctx context.Context, p *app.Publisher, ready func() error, retry time.Duration, follow func(context.Context)) {
	for {
		wait := retry
		if ready() == nil {
			p.Pass(ctx)
			if follow != nil {
				follow(ctx)
			}
			wait = p.Every()
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-p.Wake():
			timer.Stop()
		case <-timer.C:
		}
	}
}
