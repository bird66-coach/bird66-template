package app

import (
	"errors"
	"sync/atomic"

	"mentor.example/server/core"
)

var (
	// ErrServedColours is returned by Set for colours that may not be served.
	ErrServedColours = errors.New("app: the colours do not pass the theme's checks")

	// ErrServedProfile is returned by Set for a profile setting that is not a whole one.
	ErrServedProfile = errors.New("app: the profile is not one an instance can run under")
)

// Served is what the member surfaces take from the served snapshot, held in memory: its
// colours and its profile. The zero value is an instance with no served snapshot: the
// default theme, and no profile. A draft never reaches it: Story 3.4 calls Set, when it
// serves a snapshot and at start.
type Served struct{ now atomic.Pointer[served] }

// served is one snapshot's. It is swapped whole, so no reader meets one snapshot's colours
// with another's profile.
type served struct {
	css     string
	setting core.ProfileSetting
	chosen  bool
}

// Set checks a snapshot's colours and its profile again and shows both. A nil setting is a
// snapshot that carries no profile. On a fault what was served before stays, all of it.
func (s *Served) Set(colours map[string]string, setting *core.ProfileSetting) error {
	stored, err := core.StoredColours(colours)
	if err != nil {
		return ErrServedColours
	}
	found, err := core.CheckColours(stored)
	if err != nil || len(found) > 0 {
		return ErrServedColours
	}
	css, err := core.ThemeCSS(stored)
	if err != nil {
		return ErrServedColours
	}
	next := served{css: css}
	if setting != nil {
		if !setting.Valid() {
			return ErrServedProfile
		}
		next.setting, next.chosen = *setting, true
	}
	s.now.Store(&next)
	return nil
}

// Stylesheet is the override the member surfaces link, empty while no role is set.
func (s *Served) Stylesheet() string {
	if now := s.now.Load(); now != nil {
		return now.css
	}
	return ""
}

// Profile is the profile the front door runs under. False means that no snapshot is served
// or that the served one carries no profile, and then there is none: teaching is not
// assumed, since a wellbeing instance's members give a consent that teaching's do not, and
// no member may sign up until the operator has chosen.
func (s *Served) Profile() (core.ProfileSetting, bool) {
	if now := s.now.Load(); now != nil {
		return now.setting, now.chosen
	}
	return core.ProfileSetting{}, false
}
