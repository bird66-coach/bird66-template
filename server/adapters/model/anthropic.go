package model

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"mentor.example/server/core"
)

// ErrNoCredential is returned when the configured vendor has no credential.
//
// It fails at construction, which is to say at process start, rather than at the first
// member turn. A server that will not be able to answer should not accept a session and
// discover that halfway through one.
var ErrNoCredential = errors.New("model: vendor credential is required")

// newAnthropicClient builds the live client.
//
// # No tools, ever
//
// A generative tool that searches more than one website or database is a search service
// under the UK Online Safety Act, with the duties that follow. This client never sets
// `Tools` on a request: not an empty slice, not a disabled one, no field at all, so the
// guarantee is structural rather than a setting someone could flip. The test suite
// asserts it against the wire body rather than against this comment.
//
// # What crosses
//
// core.ModelRequest carries an assembled prompt and no member object, so no name and no
// identifier can reach the vendor from here. That is a property of the type, not of this
// function's care.
//
// # Thinking: adaptive at low effort, not disabled
//
// Latency is the product's dominant constraint, which argues for disabling reasoning.
// But disabling thinking on the larger models has a documented failure mode: the model
// may emit its reasoning tags into the visible response. On this path that text would
// pass the output filter, reach the synthesiser and be spoken aloud to the member. The
// vendor's own guidance is to prefer low effort over disabling, so the session's calls ask
// for adaptive thinking and carry the latency argument in effort instead.
func newAnthropicClient(cfg Config, hc *http.Client) (clientFunc, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, fmt.Errorf("%w: vendor %q", ErrNoCredential, cfg.Vendor)
	}

	// The SDK reads nothing from the environment or the home directory: every setting it
	// uses is a value here. Its client ignores the proxy variables, so a call goes to the
	// configured host and nowhere else.
	options := []option.RequestOption{
		option.WithoutEnvironmentDefaults(),
		option.WithHTTPClient(hc),
		option.WithAPIKey(cfg.APIKey),
	}
	if endpoint := strings.TrimSpace(cfg.Endpoint); endpoint != "" {
		// Empty means the vendor default. A configured endpoint is how the conformance
		// run and the tests reach a server that is not the vendor's.
		options = append(options, option.WithBaseURL(endpoint))
	}
	client := anthropic.NewClient(options...)

	return func(ctx context.Context, req core.ModelRequest) (core.ModelResponse, error) {
		effort, err := effortFor(req.Effort)
		if err != nil {
			return core.ModelResponse{}, err
		}
		params := anthropic.MessageNewParams{
			Model:     anthropic.Model(req.Model),
			MaxTokens: int64(req.MaxTokens),
			Messages:  messagesFor(req.Conversation),
			Thinking:  thinkingFor(req.Thinking),
		}
		if effort != "" {
			params.OutputConfig = anthropic.OutputConfigParam{Effort: effort}
		}
		if blocks := systemFor(req.System); len(blocks) > 0 {
			params.System = blocks
		}

		// The context is the member's request context. When they hang up this returns
		// rather than holding a call open on their behalf: nothing is left listening.
		message, err := client.Messages.New(ctx, params)
		if err != nil {
			return core.ModelResponse{}, describe(err)
		}

		// A safety classifier on the vendor's side may decline the request. That arrives
		// as a 200 with a refusal stop reason, so the reply must be read only after the
		// stop reason has been looked at. Nothing spoken is the honest outcome: it is a
		// hold, and it is not an error to log as a failure.
		if message.StopReason == anthropic.StopReasonRefusal {
			// A refusal is still a billed call, so its usage travels with it. Dropping it
			// here would make the cost of refusals invisible, which is the one class of
			// turn where nobody would think to look.
			return core.ModelResponse{
				Model: string(message.Model),
				Usage: core.ModelUsage{
					Cached:     int(message.Usage.CacheReadInputTokens),
					Uncached:   int(message.Usage.InputTokens),
					CacheWrite: int(message.Usage.CacheCreationInputTokens),
					Output:     int(message.Usage.OutputTokens),
				},
			}, nil
		}

		var text strings.Builder
		for _, block := range message.Content {
			if variant, ok := block.AsAny().(anthropic.TextBlock); ok {
				text.WriteString(variant.Text)
			}
		}

		// The budget ran out before the model said anything — thinking spent it, or the
		// ceiling was set too low. Returning empty text here would travel down the
		// session path as a hold: no audio, no reply, no error, and a member who
		// waited and heard nothing. It is a fault and it is reported as one; the caller
		// retries on the error path, not on the silence path.
		if message.StopReason == anthropic.StopReasonMaxTokens && strings.TrimSpace(text.String()) == "" {
			return core.ModelResponse{}, fmt.Errorf("model: the reply hit max_tokens with nothing spoken "+
				"(model %s, output tokens %d)", message.Model, message.Usage.OutputTokens)
		}

		return core.ModelResponse{
			Text:      strings.TrimSpace(text.String()),
			Model:     string(message.Model),
			Truncated: message.StopReason == anthropic.StopReasonMaxTokens,
			Usage: core.ModelUsage{
				Cached:     int(message.Usage.CacheReadInputTokens),
				Uncached:   int(message.Usage.InputTokens),
				CacheWrite: int(message.Usage.CacheCreationInputTokens),
				Output:     int(message.Usage.OutputTokens),
			},
		}, nil
	}, nil
}

// thinkingFor renders the caller's reasoning mode in the vendor's words.
//
// An unknown or empty value sends NOTHING rather than guessing a default. The two modes
// differ per model in ways a default cannot be right about, so the caller says which it
// wants and silence here means silence on the wire.
func thinkingFor(mode core.Thinking) anthropic.ThinkingConfigParamUnion {
	switch mode {
	case core.ThinkingAdaptive:
		return anthropic.ThinkingConfigParamUnion{
			OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{},
		}
	case core.ThinkingOff:
		return anthropic.ThinkingConfigParamUnion{
			OfDisabled: &anthropic.ThinkingConfigDisabledParam{},
		}
	}
	return anthropic.ThinkingConfigParamUnion{}
}

// ErrUnknownEffort is returned when a request carries an effort that is none of core's
// three.
var ErrUnknownEffort = errors.New("model: unknown effort")

// effortFor renders the caller's effort in the vendor's words. Empty sends nothing; a
// value that is none of core's three is refused rather than passed through.
func effortFor(effort core.Effort) (anthropic.OutputConfigEffort, error) {
	switch effort {
	case "":
		return "", nil
	case core.EffortLow:
		return anthropic.OutputConfigEffortLow, nil
	case core.EffortMedium:
		return anthropic.OutputConfigEffortMedium, nil
	case core.EffortHigh:
		return anthropic.OutputConfigEffortHigh, nil
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownEffort, effort)
}

// systemFor renders the assembled blocks, carrying each one's caching breakpoint.
//
// The order is the caller's and is preserved exactly, because the order matters and there
// is no error message if it is wrong. A breakpoint is a `cache_control` marker on the
// block's content; measuring whether the cache fires is only possible because these
// markers are here.
func systemFor(blocks []core.Block) []anthropic.TextBlockParam {
	if len(blocks) == 0 {
		return nil
	}
	out := make([]anthropic.TextBlockParam, 0, len(blocks))
	for _, b := range blocks {
		// AN EMPTY BLOCK IS DROPPED, and it must be.
		//
		// The vendor rejects an empty text block with a 400, and a caching breakpoint on
		// one is doubly meaningless. This is reachable on the ordinary path, not at an
		// edge: a block may render nothing for most members on most turns. Dropping it
		// here does not disturb the ordering: the blocks keep their identity and order in
		// core.Prompt, and the wire carries the text that exists, in the same order.
		if strings.TrimSpace(b.Text) == "" {
			continue
		}
		block := anthropic.TextBlockParam{Text: b.Text}
		if b.Cache {
			block.CacheControl = anthropic.NewCacheControlEphemeralParam()
		}
		out = append(out, block)
	}
	return out
}

// messagesFor renders the conversation so far, oldest first.
//
// Roles are labelled because the conversation is a conversation: a model that cannot tell
// its own previous words from the member's will attribute one to the other.
//
// A conversation must open with the member. The vendor rejects a leading assistant turn,
// and the product has nothing to say before someone has spoken.
func messagesFor(conversation []core.Exchange) []anthropic.MessageParam {
	out := make([]anthropic.MessageParam, 0, len(conversation))
	for _, e := range conversation {
		if strings.TrimSpace(e.Text) == "" {
			continue
		}
		if e.Member {
			out = append(out, anthropic.NewUserMessage(anthropic.NewTextBlock(e.Text)))
			continue
		}
		out = append(out, anthropic.NewAssistantMessage(anthropic.NewTextBlock(e.Text)))
	}
	return out
}

// describe turns a vendor error into one this system can act on.
//
// "The model did not answer" is the same sentence for a bad credential, a rate limit, an
// overloaded vendor and a network partition, and those want different responses from
// whoever reads the log. The SDK returns one error type for every non-2xx, so the status
// is the thing worth naming.
//
// The vendor's message may quote the request it rejected, and the request carries a
// member's words. Only the status and the request identifier are named here; the
// vendor's body is deliberately not included.
func describe(err error) error {
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		return fmt.Errorf("model: vendor call: %w", err)
	}

	switch apiErr.StatusCode {
	case 401, 403:
		return fmt.Errorf("model: vendor rejected the credential (%d, request %s)",
			apiErr.StatusCode, apiErr.RequestID)
	case 429:
		return fmt.Errorf("model: vendor rate limit (%d, request %s)",
			apiErr.StatusCode, apiErr.RequestID)
	case 529:
		return fmt.Errorf("model: vendor overloaded (%d, request %s)",
			apiErr.StatusCode, apiErr.RequestID)
	default:
		return fmt.Errorf("model: vendor call failed (%d, request %s)",
			apiErr.StatusCode, apiErr.RequestID)
	}
}

// newTransport is the default transport with the proxy variables ignored, and the SDK's
// own ten-minute bound on waiting for a response's header.
func newTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil
	t.ResponseHeaderTimeout = 10 * time.Minute
	return t
}
