// Package model is the model adapter: it meets ports.Model for the configured vendor.
//
// There is one call through which every model request passes, Adapter.Stream. There is
// no registry, no plugin point and no second abstraction layer. A vendor is selected by a
// value in the adapter's Config, and the client is constructed from that value, so
// switching vendor is a configuration change and never a code change.
//
// # Only a listed model is called
//
// A request names its model, and the adapter calls it only if core's list has a row for it
// (core.LookupModel). The list holds no model that needs its prompts retained, so none can
// be reached from here. The rule on what may be chosen is core's alone, and a save, CI and
// this package read the one list.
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
	"time"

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
}

// Validate refuses a configuration the adapter cannot use.
func (c Config) Validate() error {
	if c.vendor() == "" {
		return errors.New("model: a vendor is required")
	}
	return nil
}

// vendor is the configured name as the list of models writes it.
func (c Config) vendor() string { return strings.ToLower(strings.TrimSpace(c.Vendor)) }

// ErrUnsupportedVendor is returned when configuration names a vendor with no client.
var ErrUnsupportedVendor = errors.New("model: unsupported vendor")

// ErrRequest is a request that is refused before the vendor is called. A fixed word after it
// says why, and nothing of the request is repeated.
var ErrRequest = errors.New("model: the request was refused before the call")

// The words of ErrRequest.
const (
	wordNoModel        = "no_model"
	wordUnknownModel   = "unknown_model"
	wordBound          = "bound"
	wordEffort         = "effort"
	wordThinking       = "thinking"
	wordThinkingOff    = "thinking_off"
	wordNoConversation = "no_conversation"
	wordFirstTurn      = "first_turn"
	wordLastTurn       = "last_turn"
	wordCacheMarkers   = "cache_markers"
)

// maxCacheMarkers is how many cache breakpoints the vendor takes in one request.
const maxCacheMarkers = 4

// callLimit ends a whole call, retries included, when its caller sets nothing shorter: a
// stream that goes quiet gives no other sign.
const callLimit = 5 * time.Minute

// Adapter is the model seam's implementation.
type Adapter struct {
	cfg Config

	// call is the constructed vendor client, chosen once at New from configuration. It
	// is unexported and has no registration mechanism: a second vendor is one more case
	// in newClient, selected by one configuration value.
	call clientFunc

	// http is the HTTP client the vendor client sends through.
	http *http.Client

	// limit is callLimit, or a test's shorter one.
	limit time.Duration
}

var _ ports.Model = (*Adapter)(nil)

// clientFunc is one vendor's streaming call: of a request that has passed prepare, to a
// model that has the row.
type clientFunc func(ctx context.Context, row core.ModelRow, req core.ModelRequest, emit func(core.ModelChunk) error) (core.ModelResponse, error)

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
	return &Adapter{cfg: cfg, call: client, http: hc, limit: callLimit}, nil
}

func newClient(cfg Config, hc *http.Client) (clientFunc, error) {
	switch cfg.vendor() {
	case "anthropic":
		// Tests point cfg.Endpoint at a server of their own, which exercises this client
		// rather than routing around it. There is no stub reachable from configuration.
		return newAnthropicClient(cfg, hc)
	default:
		// A second vendor arrives here as one additional case.
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedVendor, cfg.Vendor)
	}
}

// Stream makes one model call, as ports.Model says.
//
// The context is the request's context. It is honoured rather than accepted: when the
// member hangs up, this returns rather than holding a call open on their behalf.
func (a *Adapter) Stream(ctx context.Context, req core.ModelRequest, emit func(core.ModelChunk) error) (core.ModelResponse, error) {
	if err := ctx.Err(); err != nil {
		return core.ModelResponse{}, fmt.Errorf("model: vendor call: %w", err)
	}
	row, req, err := prepare(a.cfg.vendor(), req)
	if err != nil {
		return core.ModelResponse{}, err
	}
	if emit == nil {
		emit = func(core.ModelChunk) error { return nil }
	}
	ctx, cancel := context.WithTimeout(ctx, a.limit)
	defer cancel()
	return a.call(ctx, row, req, emit)
}

// Capabilities reports what a model of the configured vendor takes, from core's list.
func (a *Adapter) Capabilities(model string) core.ModelCapabilities {
	row, _ := core.LookupModel(a.cfg.vendor(), model)
	return row.Capabilities
}

// prepare holds a request to what the vendor would refuse with a bare 400, or would take
// and answer in another way than the caller meant, and returns it as it is sent: without
// its empty turns and blocks, and without what the model does not take. It builds none: a
// request is built in core alone (seam assertion 20).
func prepare(vendor string, req core.ModelRequest) (core.ModelRow, core.ModelRequest, error) {
	refuse := func(word string) (core.ModelRow, core.ModelRequest, error) {
		return core.ModelRow{}, req, fmt.Errorf("%w: %s", ErrRequest, word)
	}
	if req.Model == "" {
		return refuse(wordNoModel)
	}
	row, ok := core.LookupModel(vendor, req.Model)
	if !ok {
		return refuse(wordUnknownModel)
	}
	if req.MaxTokens < 1 {
		return refuse(wordBound)
	}

	switch req.Effort {
	case "", core.EffortLow, core.EffortMedium, core.EffortHigh:
	default:
		return refuse(wordEffort)
	}
	if !row.Capabilities.Has(core.CapabilityEffort) {
		req.Effort = ""
	}
	switch req.Thinking {
	case "", core.ThinkingAdaptive, core.ThinkingOff:
	default:
		return refuse(wordThinking)
	}
	switch {
	case req.Thinking == core.ThinkingOff && !row.Capabilities.Has(core.CapabilityThinkingOff):
		// Left out in silence, the model would think, and be slow, unseen.
		return refuse(wordThinkingOff)
	case req.Thinking == core.ThinkingAdaptive && !row.Capabilities.Has(core.CapabilityThinking):
		req.Thinking = ""
	}

	req.Conversation = spoken(req.Conversation)
	switch n := len(req.Conversation); {
	case n == 0:
		return refuse(wordNoConversation)
	case !req.Conversation[0].Member:
		return refuse(wordFirstTurn)
	case !req.Conversation[n-1].Member:
		// The vendor would take the mentor's last words as the opening of its own reply.
		return refuse(wordLastTurn)
	}

	req.System = filled(req.System)
	markers := 0
	for _, b := range req.System {
		if b.Cache {
			markers++
		}
	}
	if markers > maxCacheMarkers {
		return refuse(wordCacheMarkers)
	}
	return row, req, nil
}

// spoken is the turns that hold words.
func spoken(conversation []core.Exchange) []core.Exchange {
	var out []core.Exchange
	for _, e := range conversation {
		if strings.TrimSpace(e.Text) != "" {
			out = append(out, e)
		}
	}
	return out
}

// filled is the blocks that hold text, in the caller's order. The vendor rejects an empty
// block, and one is reachable on the ordinary path: a block may render nothing for most
// members on most turns. A block's cache marker says that everything up to its end is to be
// cached, so an empty one's moves to the last block before it that is not empty. With none
// before it there is nothing to cache.
func filled(blocks []core.Block) []core.Block {
	var out []core.Block
	for _, b := range blocks {
		switch {
		case strings.TrimSpace(b.Text) != "":
			out = append(out, b)
		case b.Cache && len(out) > 0:
			out[len(out)-1].Cache = true
		}
	}
	return out
}
