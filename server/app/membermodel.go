package app

import (
	"context"
	"errors"

	"mentor.example/server/core"
	"mentor.example/server/ports"
)

var (
	// ErrNoModel is a call with no model named: the snapshot its session began with was
	// published before a revision named one. The default is not assumed. The operator's next
	// save that changes anything, once published, mends it.
	ErrNoModel = errors.New("app: the revision names no model")

	// ErrVendorNotConfigured is a pin of another vendor than the one this instance calls.
	ErrVendorNotConfigured = errors.New("app: the revision's model is of a vendor this instance does not call")
)

// MayNotServe is a vendor whose processor terms record, as it is served now, is not
// complete: what is missing of it, in core's words.
type MayNotServe struct{ Missing []core.TermsItem }

func (m *MayNotServe) Error() string { return "app: the model's vendor may not serve members" }

// MemberModel is the one way to call a model for a member (Story 5.3). It takes a prompt and
// never a request, so no caller can hand it one that core did not build; and it asks at
// every call whether the vendor may serve members, so that one whose record is withdrawn
// stops at the next turn. Nothing else holds the bare port for a member's words: the seam
// check keeps it so.
type MemberModel struct {
	port   ports.Model
	served *Served
	party  core.Party
	cost   func(micros int64)
}

// NewMemberModel is made at the composition root of the adapter, what is served, the
// adapter's vendor as the processor terms know it, and what is told each call's cost, in
// millionths of a US dollar. It panics without any of them.
func NewMemberModel(port ports.Model, served *Served, party core.Party, cost func(micros int64)) *MemberModel {
	if port == nil || served == nil || cost == nil || party == (core.Party{}) {
		panic("app: NewMemberModel was given no port, no served snapshot, no party or no cost function")
	}
	return &MemberModel{port: port, served: served, party: party, cost: cost}
}

// Stream answers a prompt with the model that is pinned, as ports.Model.Stream does. The pin
// is the caller's, from the snapshot its session began with: a session keeps its model. The
// terms are the ones served now. A refusal here is ErrNoModel, ErrVendorNotConfigured or a
// *MayNotServe, and nothing has then been sent. The cost is reported for every call that was
// made, whether or not it failed.
func (m *MemberModel) Stream(ctx context.Context, pin core.ModelPin, p core.Prompt, with core.CallSettings, emit func(core.ModelChunk) error) (core.ModelResponse, error) {
	if pin == (core.ModelPin{}) {
		return core.ModelResponse{}, ErrNoModel
	}
	if pin.Vendor != m.party.Vendor {
		return core.ModelResponse{}, ErrVendorNotConfigured
	}
	if may, missing := m.served.MayServe(m.party); !may {
		return core.ModelResponse{}, &MayNotServe{Missing: missing}
	}
	got, err := m.port.Stream(ctx, p.Request(pin.Model, with), emit)
	m.cost(got.CostMicros)
	return got, err
}
