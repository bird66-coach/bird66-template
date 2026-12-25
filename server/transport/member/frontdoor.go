package member

import (
	"context"
	"errors"
	"net/http"

	"mentor.example/server/app"
	"mentor.example/server/transport/surface"
)

// frontDoor runs a member's front door, as app's FrontDoor does.
type frontDoor interface {
	Next(ctx context.Context, id app.MemberID) (app.Sheet, error)
	Press(ctx context.Context, id app.MemberID, step app.Step, version string) (app.Sheet, error)
	Decline(id app.MemberID)
}

// sheet is one sheet as the app is told it. Audio is the place of the spoken disclosure, which
// Story 5.10 fills: until then it is there and null.
type sheet struct {
	Status  string   `json:"status"`
	Step    app.Step `json:"step"`
	Number  int      `json:"number"`
	Total   int      `json:"total"`
	Version string   `json:"version"`
	Heading string   `json:"heading,omitempty"`
	Body    string   `json:"body"`
	Purpose string   `json:"purpose,omitempty"`
	Audio   *string  `json:"audio"`
}

func replySheet(w http.ResponseWriter, s app.Sheet) {
	if s.Passed() {
		surface.Reply(w, map[string]string{"status": "passed"})
		return
	}
	surface.Reply(w, sheet{Status: "sheet", Step: s.Step, Number: s.Number, Total: s.Total, Version: s.Version,
		Heading: s.Heading, Body: s.Body, Purpose: s.Purpose})
}

// refuseFrontDoor is refuse with its log line, which carries the answer's code alone.
func (g *group) refuseFrontDoor(w http.ResponseWriter, err error) {
	if errors.Is(err, app.ErrMemberGone) {
		surface.ClearCookie(w, MemberCookie)
	}
	g.Log.Info("front door refused", "reason", refuse(w, err))
}

// nextSheet is the sheet a member sees now, or that there is none left.
func (g *group) nextSheet(w http.ResponseWriter, r *http.Request) {
	s, err := g.FrontDoor.Next(r.Context(), sessionOf(r.Context()).Member)
	if err != nil {
		g.refuseFrontDoor(w, err)
		return
	}
	replySheet(w, s)
}

// passSheet passes the sheet the member was shown, at the version they were shown, and answers
// with the next. The suitability sheet is passed only with its attestation.
func (g *group) passSheet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Step     string `json:"step"`
		Version  string `json:"version"`
		Attested bool   `json:"attested"`
	}
	read := surface.Decode(r, &body)
	step, ok := app.StepOf(body.Step)
	if !read || !ok || app.NeedsAttesting(step) && !body.Attested {
		g.refuseFrontDoor(w, errBadBody)
		return
	}
	next, err := g.FrontDoor.Press(r.Context(), sessionOf(r.Context()).Member, step, body.Version)
	if err != nil {
		g.refuseFrontDoor(w, err)
		return
	}
	if step.Event() != "" { // the adults-only sheet records nothing
		g.Log.Info("front door step recorded", "step", string(step))
	}
	replySheet(w, next)
}

// declineSheet ends the member's run. It writes nothing and asks nothing of what is served.
func (g *group) declineSheet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Step string `json:"step"`
	}
	read := surface.Decode(r, &body)
	step, ok := app.StepOf(body.Step)
	if !read || !ok {
		g.refuseFrontDoor(w, errBadBody)
		return
	}
	g.FrontDoor.Decline(sessionOf(r.Context()).Member)
	g.Log.Info("front door declined", "step", string(step))
	surface.NoContent(w)
}

// privacyNotice is the served privacy notice, for anyone: the sign-in screen asks for an
// address, so it is read before that.
func (g *group) privacyNotice(w http.ResponseWriter, _ *http.Request) {
	n, ok := g.Notice()
	if !ok {
		surface.Refuse(w, http.StatusNotFound, "not_found")
		return
	}
	surface.Reply(w, map[string]string{"version": n.Version, "text": n.Text})
}
