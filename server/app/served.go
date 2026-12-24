package app

import (
	"errors"
	"sync/atomic"

	"mentor.example/server/core"
)

// ErrServedColours is returned by Set for colours that may not be served.
var ErrServedColours = errors.New("app: the colours do not pass the theme's checks")

// ServedTheme is the colours the member surfaces show: the served snapshot's, held in
// memory. The zero value shows the default theme, which is what an instance with no served
// snapshot shows. A draft never reaches it: Story 3.4 calls Set, when it serves a snapshot
// and at start.
type ServedTheme struct{ css atomic.Pointer[string] }

// Set checks a snapshot's colours again and shows them. On a fault what was shown before
// stays.
func (s *ServedTheme) Set(colours map[string]string) error {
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
	s.css.Store(&css)
	return nil
}

// Stylesheet is the override the member surfaces link, empty while no role is set.
func (s *ServedTheme) Stylesheet() string {
	if css := s.css.Load(); css != nil {
		return *css
	}
	return ""
}
