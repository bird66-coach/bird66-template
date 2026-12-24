package app

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"mentor.example/server/infra/github"
)

// Connecting the operator's own GitHub App (AC 1; AD-13). GitHub gives the App's private
// key once, in the answer to the code its page sends back; the instance hands it to the
// operator's page in one answer and keeps nothing of it. The operator stores it as a
// hosting variable, and the instance reads it from there alone.

const (
	wordNoRepository = "github_no_repository"
	wordConnected    = "github_connected"
	wordStateRefused = "state_refused"
	wordNotConverted = "conversion_refused"

	// stateLife is as long as GitHub gives the whole flow.
	stateLife = time.Hour
	// maxCode is longer than any code GitHub sends.
	maxCode = 200
)

// ConnectorSettings is what a Connector is made from.
type ConnectorSettings struct {
	API        string // GitHub's API address
	Repository string // owner/name, empty when the variable is not set
	Connected  bool   // an App is configured
	Host       string // the console's host, for the App's name
	Origin     string // the console's origin
	Now        func() time.Time
	Log        *slog.Logger
}

// Connector runs the flow that registers the App. What it holds is in memory: a state for
// each operator who has begun.
type Connector struct {
	ConnectorSettings
	mu     sync.Mutex
	states map[string]issued // by the operator's identifier, so that signing in again keeps it
}

type issued struct {
	value string
	ends  time.Time
}

// NewConnector returns a connector. It calls nobody.
func NewConnector(s ConnectorSettings) *Connector {
	return &Connector{ConnectorSettings: s, states: map[string]issued{}}
}

// Registration is the form the operator's browser posts to GitHub: where to, and the one
// field it holds. The address carries the state.
type Registration struct{ Address, Manifest string }

// Begin starts the flow for an operator. A second one replaces the first.
func (c *Connector) Begin(operator string, organisation bool) (Registration, error) {
	owner, _, _ := strings.Cut(c.Repository, "/")
	switch {
	case owner == "":
		return Registration{}, &Blocked{Word: wordNoRepository}
	case c.Connected:
		return Registration{}, &Blocked{Word: wordConnected}
	}
	manifest, err := github.Manifest(c.Host, c.Origin)
	if err != nil {
		return Registration{}, err
	}
	state := rand.Text() // 128 bits and more
	c.mu.Lock()
	defer c.mu.Unlock()
	c.states[operator] = issued{state, c.Now().Add(stateLife)}
	return Registration{github.RegisterAddress(owner, organisation, state), manifest}, nil
}

// Registered is the App as the operator is shown it, once.
type Registered struct{ AppID, InstallPage, Key string }

// Finish takes what GitHub's page sent the operator's browser back with, and exchanges the
// code for the App. The state is spent by the first use that matches it, whatever the
// exchange then comes to: GitHub answers a code once too.
func (c *Connector) Finish(ctx context.Context, operator, code, state string) (Registered, error) {
	if !c.spend(operator, state) || code == "" || len(code) > maxCode {
		return Registered{}, &Blocked{Word: wordStateRefused}
	}
	app, err := github.Convert(ctx, c.API, code)
	if err != nil {
		var e *github.Error
		if errors.As(err, &e) {
			c.Log.Warn("github call failed", "call", e.Call, "status", e.Status)
		}
		if errors.Is(err, github.ErrUnreachable) {
			return Registered{}, &Blocked{Word: wordUnreachable}
		}
		return Registered{}, &Blocked{Word: wordNotConverted}
	}
	return Registered{AppID: app.AppID, InstallPage: github.InstallAddress(app.Slug), Key: app.Key}, nil
}

func (c *Connector) spend(operator, state string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	held, ok := c.states[operator]
	if !ok || !c.Now().Before(held.ends) || subtle.ConstantTimeCompare([]byte(held.value), []byte(state)) != 1 {
		return false
	}
	delete(c.states, operator)
	return true
}
