package app

import (
	"errors"
	"fmt"
	"sync/atomic"

	"mentor.example/server/core"
)

// ErrServedColours is returned for colours that may not be served.
var ErrServedColours = errors.New("app: the colours do not pass the theme's checks")

// Snapshot is what the instance serves its members: one published revision whose commit
// passed, composed with the pack. It is made whole and replaced whole.
type Snapshot struct {
	RevisionID  string
	ContentHash string
	PromptHash  string    // the assembled prompt hash a session records
	Stylesheet  string    // the operator's colours, empty while no role is set
	Pack        core.Pack // the verified pack with the snapshot's additions
}

// Served holds the served snapshot in memory. The zero value serves none: the member
// surfaces then show the default theme, and no member session may start, since Current is
// the only way to a composed pack. A draft never reaches it.
type Served struct{ now atomic.Pointer[Snapshot] }

// Current is the snapshot being served. False is that there is none, and a route that
// serves a member refuses.
func (s *Served) Current() (Snapshot, bool) {
	if snap := s.now.Load(); snap != nil {
		return *snap, true
	}
	return Snapshot{}, false
}

// Stylesheet is the override the member surfaces link, empty while no role is set and while
// no snapshot is served.
func (s *Served) Stylesheet() string {
	snap, _ := s.Current()
	return snap.Stylesheet
}

// Set replaces what is served, whole.
func (s *Served) Set(snap Snapshot) { s.now.Store(&snap) }

// stylesheet checks a snapshot's colours again and makes the member surfaces' stylesheet.
func stylesheet(colours map[string]string) (string, error) {
	stored, err := core.StoredColours(colours)
	if err != nil {
		return "", ErrServedColours
	}
	found, err := core.CheckColours(stored)
	if err != nil || len(found) > 0 {
		return "", ErrServedColours
	}
	css, err := core.ThemeCSS(stored)
	if err != nil {
		return "", ErrServedColours
	}
	return css, nil
}

// compose is core.Compose, as a value a test can put another in the place of: no story
// writes an overlay yet, so none can be refused by it.
type compose func(core.Pack, core.Overlays) (core.Pack, error)

// overlaysOf is the additions a snapshot holds. No kind of overlay has a path until Story
// 3.8, so every snapshot holds none.
func overlaysOf(core.Snapshot) core.Overlays { return core.Overlays{} }

// servable makes what is served from a verified snapshot, or says in one word why it may
// not be.
func servable(s core.Snapshot, promptHash string, pack core.Pack, with compose) (Snapshot, string, error) {
	composed, err := with(pack, overlaysOf(s))
	if err != nil {
		return Snapshot{}, wordOverlayRefused, fmt.Errorf("app: %w", err)
	}
	var b core.Business
	if body, ok := s.Bodies[core.PathBusiness]; ok {
		if b, err = core.ParseBusiness(body); err != nil {
			return Snapshot{}, wordColoursRefused, ErrServedColours
		}
	}
	css, err := stylesheet(b.Colours)
	if err != nil {
		return Snapshot{}, wordColoursRefused, err
	}
	return Snapshot{RevisionID: s.RevisionID, ContentHash: s.ContentHash, PromptHash: promptHash, Stylesheet: css, Pack: composed}, "", nil
}
