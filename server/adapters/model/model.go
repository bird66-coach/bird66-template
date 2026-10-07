// Package model is the model adapter: it meets ports.Model for the configured vendor.
//
// There is one call through which every model request passes, Adapter.Stream. There is
// no registry, no plugin point and no second abstraction layer. A vendor is selected by a
// value in the adapter's Config, and the client is constructed from that value, so
// switching vendor is a configuration change and never a code change.
//
// # One model identifier is refused
//
// One model is not available under zero data retention, so it may not be configured into
// this path whatever else is permitted. The adapter refuses it at construction and again
// before each call: a prompt is a request, a check is a control, and neither is removed on
// the grounds that the other exists. The configuration package keeps its own copy of the
// same rule and refuses it at load; see forbiddenModelFragments.
//
// # What crosses to the vendor
//
// No member name and no member identifier ever leaves for the vendor. core.ModelRequest
// takes an assembled prompt and carries no member object and no identifier, so the
// constraint holds structurally rather than by review.
package model

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"mentor.example/server/core"
	"mentor.example/server/ports"
)

// Config is everything the adapter needs to construct its client. It is filled from the
// configuration package by the composition root.
type Config struct {
	// Vendor names the model vendor. "anthropic" today.
	Vendor string

	// Endpoint is the vendor's API base URL. Empty means the vendor default.
	Endpoint string

	// APIKey is the vendor credential.
	APIKey string

	// DefaultModel is the identifier a request with no model of its own is sent to.
	DefaultModel string
}

// Validate refuses a configuration the adapter cannot or may not use.
func (c Config) Validate() error {
	if strings.TrimSpace(c.Vendor) == "" {
		return errors.New("model: a vendor is required")
	}
	if strings.TrimSpace(c.DefaultModel) == "" {
		return errors.New("model: a default model is required")
	}
	return permitted(c.DefaultModel)
}

// forbiddenModelFragments are substrings that may never appear in a model identifier
// sent through this adapter. They are fragments matched as substrings, not identifiers
// matched for equality: a dated identifier or a vendor alias is not equal to any fixed
// string, and the rule is about the model.
//
// This is a copy. The configuration package keeps the same rule in
// ForbiddenCoachModelFragments and refuses it at load; this adapter may not import that
// package, so it carries its own for the refusal before each call. Change both together.
var forbiddenModelFragments = []string{
	"fable-5",
}

func isForbiddenModel(model string) bool {
	normalised := strings.ToLower(strings.TrimSpace(model))
	for _, fragment := range forbiddenModelFragments {
		if strings.Contains(normalised, fragment) {
			return true
		}
	}
	return false
}

// ErrForbiddenModel is returned when a request or the configuration names a model that
// may not be sent through this adapter.
var ErrForbiddenModel = errors.New("model: model forbidden on this path")

// ErrUnsupportedVendor is returned when configuration names a vendor with no client.
var ErrUnsupportedVendor = errors.New("model: unsupported vendor")

// Adapter is the model seam's implementation.
type Adapter struct {
	cfg Config

	// call is the constructed vendor client, chosen once at New from configuration. It
	// is unexported and has no registration mechanism: a second vendor is one more case
	// in newClient, selected by one configuration value.
	call clientFunc

	// http is the HTTP client the vendor client sends through.
	http *http.Client
}

var _ ports.Model = (*Adapter)(nil)

type clientFunc func(ctx context.Context, req core.ModelRequest) (core.ModelResponse, error)

// New constructs the adapter from configuration.
func New(cfg Config) (*Adapter, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	hc := &http.Client{Transport: newTransport()}
	client, err := newClient(cfg, hc)
	if err != nil {
		return nil, err
	}
	return &Adapter{cfg: cfg, call: client, http: hc}, nil
}

func newClient(cfg Config, hc *http.Client) (clientFunc, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Vendor)) {
	case "anthropic":
		// Tests point cfg.Endpoint at a server of their own, which exercises this client
		// rather than routing around it. There is no stub reachable from configuration.
		return newAnthropicClient(cfg, hc)
	default:
		// A second vendor arrives here as one additional case.
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedVendor, cfg.Vendor)
	}
}

// Stream makes one model call.
//
// The vendor call does not stream yet: it makes one request, and emit is called once with
// the whole reply's text when the reply arrives. The port's signature is already the
// streaming one, and the vendor call is made to stream later without changing it. A
// refusal or an empty reply calls emit not at all. A nil emit is permitted and means the
// caller wants only the return value. An error from emit ends the call and is returned.
//
// The context is the request's context. It is honoured rather than accepted: when the
// member hangs up, this returns rather than holding a call open on their behalf.
func (a *Adapter) Stream(ctx context.Context, req core.ModelRequest, emit func(core.ModelChunk) error) (core.ModelResponse, error) {
	if err := ctx.Err(); err != nil {
		return core.ModelResponse{}, err
	}
	if req.Model == "" {
		req.Model = a.cfg.DefaultModel
	}
	if err := permitted(req.Model); err != nil {
		return core.ModelResponse{}, err
	}
	resp, err := a.call(ctx, req)
	if err != nil {
		return core.ModelResponse{}, err
	}
	if emit != nil && resp.Text != "" {
		if err := emit(core.ModelChunk{Text: resp.Text}); err != nil {
			return core.ModelResponse{}, err
		}
	}
	return resp, nil
}

// Capabilities reports what this adapter supports: caching, effort and thinking.
func (a *Adapter) Capabilities() core.ModelCapabilities {
	return core.ModelCapabilities{core.CapabilityCaching, core.CapabilityEffort, core.CapabilityThinking}
}

// Config returns the adapter's configuration, so the composition root can report what the
// process is configured to call without reaching for globals.
func (a *Adapter) Config() Config { return a.cfg }

func permitted(model string) error {
	if isForbiddenModel(model) {
		return fmt.Errorf("%w: %q is unavailable under zero data retention", ErrForbiddenModel, model)
	}
	return nil
}
