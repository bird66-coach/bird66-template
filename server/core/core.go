// Package core is the coaching core: seam 3.
//
// Seam 3: "The coaching core imports nothing from storage, transport or any
// provider. Plain data in, plain data out. This is the layer that must survive
// everything around it being replaced."
//
// The import list of this package is the seam. It is asserted in CI by cmd/seamcheck's
// assertion 4, which holds core to a short list of standard packages that read and write
// nothing — no net/http, no database/sql, no os, no vendor SDK, no sibling package — and
// forbids the clock.
//
// Story 1.1 built the turn-handling *shape*; story 1.7 put the coaching beside it in
// prompt.go, reply.go and safety.go. Respond stays the admission check it always was.
package core

import (
	"context"
	"errors"
	"strings"
)

// MemberID identifies the member whose turn this is.
//
// Seam 1 threads a member identifier through every member-data
// read and write. The core does no persistence at all, but it carries the identifier so
// that no caller has to reconstruct it and so the shape is right from the first line.
//
// This value never crosses to the model vendor. The coach adapter takes an
// assembled prompt, not a member.
type MemberID string

// Pseudonym is the identifier a member's log rows carry in place of the member's own: 128
// random bits, made with the member row and derived from nothing in it. A MemberID never
// appears where a Pseudonym belongs, and the two types keep a caller from passing one for
// the other.
type Pseudonym string

// Turn is what arrives: plain data.
type Turn struct {
	// Member is whose turn this is.
	Member MemberID

	// Text is the transcribed member utterance. Audio never reaches the server;
	// the client transcribes on device and sends text.
	Text string
}

// Reply is what leaves: plain data.
type Reply struct {
	// Text is what the coach says. Empty means the coach says nothing — a `<hold>`
	// in the architecture's terms, which produces no voice call and no cost. It is
	// represented here as a distinct state rather than as an empty string by
	// accident, because a coach obliged to speak on every turn is a chatbot.
	Text string

	// Hold is true when the coach deliberately says nothing.
	Hold bool
}

// ErrEmptyTurn is returned when a turn carries no text at all.
var ErrEmptyTurn = errors.New("core: turn carries no text")

// ErrNoMember is returned when a turn carries no member identifier (seam 1).
var ErrNoMember = errors.New("core: turn carries no member identifier")

// Respond shapes one turn into one reply.
//
// The context is the request's context and it originates at the transport handler
// (amendment B). It is threaded rather than ignored so that when the member hangs up,
// work started on their behalf stops: "nothing is left listening."
//
// It admits or refuses the turn and says nothing itself: the reply's text comes from the
// assembled prompt (Assemble) through seam 6, which this package may not import. There
// is no model call here and there never will be one.
func Respond(ctx context.Context, t Turn) (Reply, error) {
	if err := ctx.Err(); err != nil {
		return Reply{}, err
	}
	if t.Member == "" {
		return Reply{}, ErrNoMember
	}
	if strings.TrimSpace(t.Text) == "" {
		return Reply{}, ErrEmptyTurn
	}
	return Reply{}, nil
}
