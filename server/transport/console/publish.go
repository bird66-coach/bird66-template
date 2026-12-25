package console

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/transport/surface"
)

// The Revisions tab: where publishing stands, the publish itself, the history and its
// export, and the flow that makes the operator's own GitHub App.

// publisher is publishing and what the tab reads of it, as app's Publisher provides them.
type publisher interface {
	State(ctx context.Context) (app.PublishState, error)
	Publish(ctx context.Context, revision string) (app.Published, error)
	History(ctx context.Context) ([]app.Revision, int, error)
	Export(ctx context.Context, w io.Writer) error
}

// connector is the flow that registers the App, as app's Connector provides it.
type connector interface {
	Begin(operator string, organisation bool) (app.Registration, error)
	Finish(ctx context.Context, operator, code, state string) (app.Registered, error)
}

type revisionBody struct {
	RevisionID  string      `json:"revision_id"`
	Author      string      `json:"author"`
	CreatedAt   time.Time   `json:"created_at"`
	ContentHash string      `json:"content_hash"`
	Checks      []checkBody `json:"checks"`
	Commit      string      `json:"commit"`
	CommitPage  string      `json:"commit_page"`
	Status      string      `json:"status"`
	Reason      string      `json:"reason"`
	Detail      string      `json:"detail"`
	Overdue     bool        `json:"overdue"`
	Served      bool        `json:"served"`
}

type checkBody struct {
	Check  string `json:"check"`
	Result string `json:"result"`
}

func revisionOf(r app.Revision) revisionBody {
	b := revisionBody{
		RevisionID: r.ID, Author: r.Author, CreatedAt: r.CreatedAt.UTC(), ContentHash: r.ContentHash, Checks: []checkBody{},
		Commit: r.Commit, CommitPage: r.CommitPage, Status: r.Label, Reason: r.Reason, Detail: r.Detail, Overdue: r.Overdue, Served: r.Served,
	}
	for _, c := range r.Checks {
		b.Checks = append(b.Checks, checkBody(c))
	}
	return b
}

func revisionOrNull(r *app.Revision) *revisionBody {
	if r == nil {
		return nil
	}
	b := revisionOf(*r)
	return &b
}

func (g *group) revisions(w http.ResponseWriter, r *http.Request) {
	list, older, err := g.Publish.History(r.Context())
	if err != nil {
		surface.Refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	body := make([]revisionBody, 0, len(list))
	for _, one := range list {
		body = append(body, revisionOf(one))
	}
	surface.Reply(w, map[string]any{"revisions": body, "older": older})
}

// exportWriter sets the download's headers when the first of it is written, so that a
// history that cannot be read at all is still answered as a refusal.
type exportWriter struct {
	http.ResponseWriter
	begun bool
}

func (e *exportWriter) Write(b []byte) (int, error) {
	if !e.begun {
		e.begun = true
		h := e.Header()
		h.Set("Content-Type", "application/json")
		h.Set("Content-Disposition", `attachment; filename="revisions.json"`)
		h.Set("Cache-Control", "no-store")
	}
	return e.ResponseWriter.Write(b)
}

func (g *group) export(w http.ResponseWriter, r *http.Request) {
	out := &exportWriter{ResponseWriter: w}
	err := g.Publish.Export(r.Context(), out)
	switch {
	case err == nil:
	case !out.begun:
		surface.Refuse(w, http.StatusServiceUnavailable, "store_unavailable")
	default:
		// Part of it is sent. The connection is cut, so that the browser does not keep a
		// file without its end as the whole history.
		g.Log.Warn("export cut short", "error", err)
		panic(http.ErrAbortHandler)
	}
}

func (g *group) publishState(w http.ResponseWriter, r *http.Request) {
	st, err := g.Publish.State(r.Context())
	if err != nil {
		surface.Refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	surface.Reply(w, map[string]any{
		"repository": st.Repository, "connected": st.Connected, "gate": st.Gate, "gate_page": st.GatePage,
		"draft": revisionOrNull(st.Draft), "checking": revisionOrNull(st.Checking), "served": st.Served, "unserved": st.Unserved,
	})
}

// publish publishes the head draft the operator is looking at. The publisher logs what came
// of it.
func (g *group) publish(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RevisionID string `json:"revision_id"`
	}
	if !surface.Decode(r, &body) {
		surface.Refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	done, err := g.Publish.Publish(r.Context(), body.RevisionID)
	var refusal *app.Refusal
	switch {
	case err == nil:
		surface.Reply(w, map[string]any{"commit": done.Commit, "confirmed": done.Confirmed})
	case errors.As(err, &refusal):
		refuseFindings(w, refusal)
	case errors.Is(err, app.ErrDraftMoved):
		surface.Refuse(w, http.StatusConflict, "draft_moved")
	case errors.Is(err, app.ErrChecksUnavailable):
		surface.Refuse(w, http.StatusServiceUnavailable, "checks_unavailable")
	case blocked(w, err):
	default:
		surface.Refuse(w, http.StatusInternalServerError, "not_published")
	}
}

// blocked answers a *app.Blocked with its word, and reports whether err was one.
func blocked(w http.ResponseWriter, err error) bool {
	var b *app.Blocked
	if !errors.As(err, &b) {
		return false
	}
	status := http.StatusConflict
	if b.Unavailable() {
		status = http.StatusServiceUnavailable
	}
	surface.ReplyStatus(w, status, map[string]string{"error": b.Word, "page": b.Commit})
	return true
}

func (g *group) gitHubBegin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Organisation bool `json:"organisation"`
	}
	if !surface.Decode(r, &body) {
		surface.Refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	form, err := g.Connect.Begin(operatorOf(r.Context()), body.Organisation)
	switch {
	case err == nil:
		surface.Reply(w, map[string]string{"address": form.Address, "manifest": form.Manifest})
	case blocked(w, err):
	default:
		surface.Refuse(w, http.StatusServiceUnavailable, "not_begun")
	}
}

// gitHubFinish answers with the App's private key, in this one answer and nowhere else.
func (g *group) gitHubFinish(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code  string `json:"code"`
		State string `json:"state"`
	}
	if !surface.Decode(r, &body) {
		surface.Refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	made, err := g.Connect.Finish(r.Context(), operatorOf(r.Context()), body.Code, body.State)
	switch {
	case err == nil:
		surface.Reply(w, map[string]string{"app_id": made.AppID, "install_page": made.InstallPage, "private_key": made.Key})
	case blocked(w, err):
	default:
		surface.Refuse(w, http.StatusServiceUnavailable, "not_finished")
	}
}
