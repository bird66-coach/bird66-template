package model

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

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

// The ways a reply that had begun is none.
var (
	// ErrModelMoved is a vendor that answered with another model than the one asked for.
	// The response names it. Nothing it said is handed on.
	ErrModelMoved = errors.New("model: another model answered than the one that was asked for")

	// ErrCutOff is a reply that closed before the vendor said it had ended.
	ErrCutOff = errors.New("model: the reply was cut off")

	// ErrNoText is a reply that ended with no text and was no refusal: the bound or the
	// context was spent before the model said anything, or it said nothing. Returned as
	// silence, it would leave a member waiting on a call that had failed.
	ErrNoText = errors.New("model: the reply ended with no text")

	// ErrReply is a reply that does not read as one, or that ended for a reason no request
	// of this package's can bring about.
	ErrReply = errors.New("model: the reply could not be read")
)

// maxRetries is how often the SDK tries again before a reply has begun. It is set in words
// so that a new version of the SDK does not move it.
const maxRetries = 2

// retryWait is the longest pause a vendor may ask for between two tries.
const retryWait = 10 * time.Second

// headerLimit is the longest wait for a reply to begin, for one try.
const headerLimit = 60 * time.Second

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
		option.WithMaxRetries(maxRetries),
		option.WithMiddleware(noLongWait),
	}
	if endpoint := strings.TrimSpace(cfg.Endpoint); endpoint != "" {
		// Empty means the vendor default. A configured endpoint is how the conformance
		// run and the tests reach a server that is not the vendor's.
		options = append(options, option.WithBaseURL(endpoint))
	}
	client := anthropic.NewClient(options...)

	return func(ctx context.Context, row core.ModelRow, req core.ModelRequest, emit func(core.ModelChunk) error) (core.ModelResponse, error) {
		// The context is the member's request context. When they hang up this returns
		// rather than holding a call open on their behalf: nothing is left listening.
		stream := client.Messages.NewStreaming(ctx, paramsFor(req))
		defer stream.Close()

		r := reply{asked: row, emit: emit}
		for !r.ended && stream.Next() {
			if err := r.take(stream.Current()); err != nil {
				return r.soFar(), err
			}
		}
		if !r.ended {
			// The SDK gives no error for a stream that closes early, so that it has not
			// ended is the only sign of it. The context is asked first: a call that was
			// given up is not a reply that was cut off.
			err := stream.Err()
			switch gone := ctx.Err(); {
			case gone != nil:
				err = fmt.Errorf("model: vendor call: %w", gone)
			case err == nil, errors.Is(err, io.ErrUnexpectedEOF), r.began && dropped(err):
				err = ErrCutOff
			default:
				err = describe(err)
			}
			return r.soFar(), err
		}
		return r.whole()
	}, nil
}

// dropped reports whether a reply that had begun ended with its connection: whatever is not
// an error the vendor sent, or an event that does not read. HTTP/2 has an error of its own
// for it, of a type net/http does not export.
func dropped(err error) bool {
	var vendor *anthropic.Error
	var syntax *json.SyntaxError
	var kind *json.UnmarshalTypeError
	return !errors.As(err, &vendor) && !errors.As(err, &syntax) && !errors.As(err, &kind)
}

// noLongWait keeps the SDK from waiting as long as a vendor asks before it tries again: it
// sets no bound of its own, and a member would wait out the whole call to be told nothing.
// Past retryWait the failure is returned at once, by its name.
func noLongWait(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
	res, err := next(r)
	if err != nil || res == nil {
		return res, err
	}
	var wait time.Duration
	if ms, err := strconv.ParseFloat(res.Header.Get("Retry-After-Ms"), 64); err == nil {
		wait = time.Duration(ms * float64(time.Millisecond))
	} else if after := res.Header.Get("Retry-After"); after != "" {
		if s, err := strconv.ParseFloat(after, 64); err == nil {
			wait = time.Duration(s * float64(time.Second))
		} else if at, err := http.ParseTime(after); err == nil {
			wait = time.Until(at)
		}
	}
	if wait > retryWait {
		res.Header.Set("X-Should-Retry", "false")
	}
	return res, nil
}

// reply is one reply as it is read.
type reply struct {
	asked core.ModelRow
	emit  func(core.ModelChunk) error

	message anthropic.Message // the vendor's totals: the model, the usage, how it ended
	began   bool              // the first event has come
	ended   bool              // the vendor's last event has come
	text    strings.Builder   // what was handed on
	held    string            // space that is handed on only if more text follows it
}

// take reads one event. The first must name the model that was asked for, and until it has,
// nothing is handed on.
func (r *reply) take(event anthropic.MessageStreamEventUnion) error {
	first := event.Type == "message_start"
	if first == r.began {
		return ErrReply // text before the first event, or a second first one
	}
	r.began = true
	if err := r.message.Accumulate(event); err != nil {
		return ErrReply // the SDK's own words can quote the event
	}
	switch event.Type {
	case "message_start":
		if string(r.message.Model) != r.asked.Model {
			return ErrModelMoved
		}
	case "content_block_start":
		if event.ContentBlock.Type == "text" {
			return r.say(event.ContentBlock.Text)
		}
	case "content_block_delta":
		if event.Delta.Type == "text_delta" {
			return r.say(event.Delta.Text)
		}
	case "message_stop":
		r.ended = true
	}
	return nil
}

// say hands a piece of text on. Space at the head of the reply is dropped, and space at its
// end is held until there is text after it, so that the pieces joined are the reply trimmed.
func (r *reply) say(piece string) error {
	piece = r.held + piece
	if r.text.Len() == 0 {
		piece = strings.TrimLeftFunc(piece, unicode.IsSpace)
	}
	said := strings.TrimRightFunc(piece, unicode.IsSpace)
	r.held = piece[len(said):]
	if said == "" {
		return nil
	}
	r.text.WriteString(said)
	return r.emit(core.ModelChunk{Text: said})
}

// soFar is what is known of a reply that failed: who answered, and what it cost until then.
func (r *reply) soFar() core.ModelResponse {
	if !r.began {
		return core.ModelResponse{}
	}
	used := core.ModelUsage{
		Cached:     int(r.message.Usage.CacheReadInputTokens),
		Uncached:   int(r.message.Usage.InputTokens),
		CacheWrite: int(r.message.Usage.CacheCreationInputTokens),
		Output:     int(r.message.Usage.OutputTokens),
	}
	// The bill is the answering model's. One the list has no row for is priced as the one
	// that was asked for.
	row := r.asked
	if answered, ok := core.LookupModel(r.asked.Vendor, string(r.message.Model)); ok {
		row = answered
	}
	return core.ModelResponse{Model: string(r.message.Model), Usage: used, CostMicros: row.Cost(used)}
}

// whole is a reply the vendor has ended, by the reason it gave.
func (r *reply) whole() (core.ModelResponse, error) {
	out := r.soFar()
	stops := map[anthropic.StopReason]core.ModelStop{
		anthropic.StopReasonEndTurn:                    core.StopEnd,
		anthropic.StopReasonMaxTokens:                  core.StopLength,
		anthropic.StopReasonModelContextWindowExceeded: core.StopContext,
	}
	if r.message.StopReason == anthropic.StopReasonRefusal {
		// A safety classifier on the vendor's side declined, before any text or in the middle
		// of it. That is a hold and not a failure, and nothing of it is to be used. It is
		// still a billed call, so its usage and its cost travel with it.
		out.Stop = core.StopRefused
		return out, nil
	}
	stop, ok := stops[r.message.StopReason]
	switch {
	case !ok:
		return out, ErrReply
	case r.text.Len() == 0:
		return out, ErrNoText
	}
	out.Text, out.Stop = r.text.String(), stop
	return out, nil
}

// paramsFor renders a request that has passed prepare in the vendor's words.
func paramsFor(req core.ModelRequest) anthropic.MessageNewParams {
	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(req.Model),
		MaxTokens: int64(req.MaxTokens),
		Messages:  messagesFor(req.Conversation),
		Thinking:  thinkingFor(req.Thinking),
		System:    systemFor(req.System),
	}
	if req.Effort != "" {
		// core's three efforts are the vendor's own words for them, and prepare lets no
		// other through.
		params.OutputConfig = anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffort(req.Effort)}
	}
	return params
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

// systemFor renders the assembled blocks, carrying each one's caching breakpoint.
//
// The order is the caller's and is preserved exactly, because the order matters and there
// is no error message if it is wrong. A breakpoint is a `cache_control` marker on the
// block's content; measuring whether the cache fires is only possible because these
// markers are here.
func systemFor(blocks []core.Block) []anthropic.TextBlockParam {
	var out []anthropic.TextBlockParam
	for _, b := range blocks {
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
func messagesFor(conversation []core.Exchange) []anthropic.MessageParam {
	out := make([]anthropic.MessageParam, 0, len(conversation))
	for _, e := range conversation {
		if e.Member {
			out = append(out, anthropic.NewUserMessage(anthropic.NewTextBlock(e.Text)))
			continue
		}
		out = append(out, anthropic.NewAssistantMessage(anthropic.NewTextBlock(e.Text)))
	}
	return out
}

// describe turns a failed call into an error this system can act on.
//
// "The model did not answer" is the same sentence for a bad credential, a rate limit, an
// overloaded vendor and a network partition, and those want different responses from
// whoever reads the log. The vendor's error is named by its type, since one that comes in
// the middle of a stream has the status of the stream, 200; and by its status when it gives
// no type that is known.
//
// The vendor's message may quote the request it rejected, and the request carries a
// member's words; the SDK's own error prints that message, and the address. So nothing of
// either is repeated: a vendor's error is its name, its status and the request's identifier,
// which finds it in the vendor's console; and any other gives its Go type alone. That the
// caller has gone, or its time is up, is asked of the context and never of the error: a
// vendor that is slow to answer makes an error that says it is a deadline's.
func describe(err error) error {
	var vendor *anthropic.Error
	if errors.As(err, &vendor) {
		return fmt.Errorf("model: %s (%d, request %s)", failure(vendor), vendor.StatusCode, requestID(vendor.RequestID))
	}
	var sent *url.Error
	if errors.As(err, &sent) {
		err = sent.Err
	}
	return fmt.Errorf("model: vendor call failed (%T)", err)
}

func failure(err *anthropic.Error) string {
	const (
		credential = "vendor rejected the credential"
		rateLimit  = "vendor rate limit"
		overloaded = "vendor overloaded"
		notFound   = "vendor has no such model"
		refused    = "vendor refused the request"
	)
	switch err.Type() {
	case anthropic.ErrorTypeAuthenticationError, anthropic.ErrorTypePermissionError:
		return credential
	case anthropic.ErrorTypeRateLimitError:
		return rateLimit
	case anthropic.ErrorTypeOverloadedError:
		return overloaded
	case anthropic.ErrorTypeNotFoundError:
		return notFound
	case anthropic.ErrorTypeInvalidRequestError:
		return refused
	}
	switch err.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return credential
	case http.StatusTooManyRequests:
		return rateLimit
	case 529:
		return overloaded
	case http.StatusNotFound:
		return notFound
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge:
		return refused
	}
	return "vendor call failed"
}

// requestID is the identifier the vendor gave a call, if it has the shape of one: it comes
// in a header, and a header can hold anything.
func requestID(id string) string {
	other := func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-')
	}
	if id == "" || len(id) > 64 || strings.ContainsFunc(id, other) {
		return "unknown"
	}
	return id
}

// newTransport is the default transport with the proxy variables ignored, and a bound on
// waiting for a response's header.
func newTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil
	t.ResponseHeaderTimeout = headerLimit
	return t
}
