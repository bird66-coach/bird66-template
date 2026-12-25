package model

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/core"
)

func streamOf(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// replay asks a vendor that answers with a body, and returns what came back and the pieces.
func replay(t *testing.T, body string) (core.ModelResponse, []string, error) {
	t.Helper()
	v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) { writeEvents(w, body) })
	var pieces []string
	got, err := adapter(t, v.config()).Stream(context.Background(), asking(), func(c core.ModelChunk) error {
		pieces = append(pieces, c.Text)
		return nil
	})
	if v.calls() != 1 {
		t.Errorf("the vendor was called %d times, want once", v.calls())
	}
	return got, pieces, err
}

// The counts every hand-made stream begins with, and what they cost at the prices of
// claude-opus-5-5 for a million tokens: the input at $4, the cache write at $5, the cache read
// at $0.20 and the output at $20.
var begun = core.ModelUsage{Uncached: 120, CacheWrite: 300, Cached: 4000, Output: 3}

const begunMicros = 480 + 1500 + 800 + 60

func ended(output int, micros int64) (core.ModelUsage, int64) {
	u := begun
	u.Output = output
	return u, 480 + 1500 + 800 + micros
}

func TestAReplyStreams(t *testing.T) {
	got, pieces, err := replay(t, streamOf(t, "reply.sse"))
	if err != nil {
		t.Fatal(err)
	}
	const text = "Take one small step.  \n\nThen rest\u00a0— a while."
	if want := []string{"Take one", " small step.", "  \n\nThen", " rest\u00a0— a while."}; !slices.Equal(pieces, want) {
		t.Errorf("the pieces are %q, want %q", pieces, want)
	}
	if got.Text != text || strings.Join(pieces, "") != text {
		t.Errorf("the text is %q and the pieces join to %q, want %q", got.Text, strings.Join(pieces, ""), text)
	}
	used, micros := ended(42, 840)
	if got.Model != testModel || got.Stop != core.StopEnd || got.Usage != used || got.CostMicros != micros {
		t.Errorf("the response is %+v, want the usage %+v at %d", got, used, micros)
	}

	// The vendor here sends its second piece only once the first was handed on, so a reply
	// that is kept until it is whole never ends.
	first, rest, _ := strings.Cut(streamOf(t, "reply.sse"), "event: something_new")
	heard := make(chan struct{})
	v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
		writeEvents(w, first)
		w.(http.Flusher).Flush()
		select {
		case <-heard:
			writeEvents(w, "event: something_new"+rest)
		case <-time.After(10 * time.Second):
		}
	})
	n := 0
	got, err = adapter(t, v.config()).Stream(context.Background(), asking(), func(core.ModelChunk) error {
		if n++; n == 2 {
			close(heard)
		}
		return nil
	})
	if err != nil || got.Text != text {
		t.Errorf("a vendor that waits to be heard: %q, %v", got.Text, err)
	}
}

func TestAnotherModelsAnswerIsRefused(t *testing.T) {
	got, pieces, err := replay(t, streamOf(t, "another-model.sse"))
	if !errors.Is(err, ErrModelMoved) || len(pieces) != 0 {
		t.Errorf("another model's answer: %v, and %q was handed on", err, pieces)
	}
	// The bill is the answering model's: Sonnet's prices are half of Opus's.
	if want := (core.ModelResponse{Model: "claude-sonnet-5-5", Usage: begun, CostMicros: begunMicros / 2}); got != want {
		t.Errorf("the response is %+v, want %+v", got, want)
	}
	// The dated form of an identifier that was asked for without it is another name too.
	got, pieces, err = replay(t, strings.Replace(streamOf(t, "reply.sse"), testModel, testModel+"-20270101", 1))
	if !errors.Is(err, ErrModelMoved) || len(pieces) != 0 || got.Model != testModel+"-20270101" || got.Text != "" || got.CostMicros != begunMicros {
		t.Errorf("a longer name, which has no row and is priced as the one asked for: %+v, %v, and %q was handed on", got, err, pieces)
	}

	got, pieces, err = replay(t, streamOf(t, "text-first.sse"))
	if !errors.Is(err, ErrReply) || len(pieces) != 0 || got != (core.ModelResponse{}) {
		t.Errorf("text before the first event: %+v, %v, and %q was handed on", got, err, pieces)
	}
	twice, _, _ := strings.Cut(streamOf(t, "reply.sse"), "event: ping")
	if _, pieces, err = replay(t, twice+streamOf(t, "reply.sse")); !errors.Is(err, ErrReply) || len(pieces) != 0 {
		t.Errorf("a second first event: %v, and %q was handed on", err, pieces)
	}
}

func TestAReplyThatWasCutOff(t *testing.T) {
	used, micros := ended(42, 840)
	for name, c := range map[string]struct {
		body   string
		pieces []string
		want   core.ModelResponse
	}{
		"in the text":         {streamOf(t, "cut-midway.sse"), []string{"Take one", " small"}, core.ModelResponse{Model: testModel, Usage: begun, CostMicros: begunMicros}},
		"before the last one": {streamOf(t, "cut-before-the-end.sse"), []string{"Take one", " small step."}, core.ModelResponse{Model: testModel, Usage: used, CostMicros: micros}},
		"an empty body":       {"", nil, core.ModelResponse{}},
	} {
		got, pieces, err := replay(t, c.body)
		if !errors.Is(err, ErrCutOff) || got != c.want || !slices.Equal(pieces, c.pieces) {
			t.Errorf("%s: %+v, %q, %v; want %+v, %q and ErrCutOff", name, got, pieces, err, c.want, c.pieces)
		}
	}

	// A connection that drops, which the client does see.
	v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
		writeEvents(w, streamOf(t, "cut-midway.sse"))
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	})
	got, err := adapter(t, v.config()).Stream(context.Background(), asking(), nil)
	if !errors.Is(err, ErrCutOff) || got.Usage != begun || got.CostMicros != begunMicros || got.Text != "" {
		t.Errorf("a dropped connection: %+v, %v", got, err)
	}
}

// TestAResetIsACutOff has a vendor over HTTP/2, as the real one is, reset the stream in the
// middle of a reply.
func TestAResetIsACutOff(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 {
			t.Errorf("control: the call came over %s", r.Proto)
		}
		writeEvents(w, streamOf(t, "cut-midway.sse"))
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	a := adapter(t, Config{Vendor: "anthropic", Endpoint: server.URL, APIKey: "test-credential"})
	a.http.Transport.(*http.Transport).TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	got, err := a.Stream(context.Background(), asking(), nil)
	if !errors.Is(err, ErrCutOff) || got.Usage != begun || got.CostMicros != begunMicros {
		t.Errorf("a stream that was reset: %+v, %v", got, err)
	}
}

// TestASlowVendorIsNotTheCallersDeadline: the error of a vendor that sends no header in time
// says it is a deadline's, and the caller's own had not come.
func TestASlowVendorIsNotTheCallersDeadline(t *testing.T) {
	release := make(chan struct{})
	v := newVendorFunc(t, func(http.ResponseWriter, map[string]any) { <-release })
	defer close(release)
	a := adapter(t, v.config())
	a.http.Transport.(*http.Transport).ResponseHeaderTimeout = 20 * time.Millisecond
	_, err := a.Stream(context.Background(), asking(), nil)
	if err == nil || errors.Is(err, context.DeadlineExceeded) || !strings.HasPrefix(err.Error(), "model: vendor call failed (") {
		t.Errorf("a vendor that is slow to answer: %v", err)
	}
}

func TestHowAReplyEnds(t *testing.T) {
	for _, c := range []struct {
		reason string
		stop   core.ModelStop
	}{
		{"end_turn", "end"}, {"max_tokens", "length"}, {"model_context_window_exceeded", "context"},
		{"stop_sequence", ""}, {"tool_use", ""}, {"pause_turn", ""}, {"a_new_reason", ""},
	} {
		ending := func(name string) string {
			return strings.Replace(streamOf(t, name), `"stop_reason":"end_turn"`, `"stop_reason":"`+c.reason+`"`, 1)
		}
		used, micros := ended(42, 840)
		got, _, err := replay(t, ending("reply.sse"))
		if c.stop != "" {
			if err != nil || got.Stop != c.stop || got.Text == "" {
				t.Errorf("%s with text: %+v, %v; want %s", c.reason, got, err, c.stop)
			}
		} else if !errors.Is(err, ErrReply) || got.Stop != "" || got.Text != "" || strings.Contains(err.Error(), c.reason) {
			t.Errorf("%s with text: %+v, %v; want ErrReply", c.reason, got, err)
		}
		if got.Usage != used || got.CostMicros != micros {
			t.Errorf("%s with text: the usage is %+v at %d", c.reason, got.Usage, got.CostMicros)
		}

		want := ErrNoText
		if c.stop == "" {
			want = ErrReply
		}
		used, micros = ended(7, 140)
		if got, pieces, err := replay(t, ending("silent.sse")); !errors.Is(err, want) || len(pieces) != 0 ||
			got != (core.ModelResponse{Model: testModel, Usage: used, CostMicros: micros}) {
			t.Errorf("%s with no text: %+v, %q, %v; want %v", c.reason, got, pieces, err, want)
		}
	}
}

func TestARefusalInMidReply(t *testing.T) {
	used, micros := ended(9, 180)
	got, pieces, err := replay(t, streamOf(t, "refused-midway.sse"))
	if want := (core.ModelResponse{Model: testModel, Stop: "refused", Usage: used, CostMicros: micros}); err != nil || got != want {
		t.Errorf("a refusal after some text: %+v, %v; want %+v", got, err, want)
	}
	if strings.Join(pieces, "") != "Words that were said before it stopped." {
		t.Errorf("control: the pieces before the refusal are %q", pieces)
	}
	used, micros = ended(0, 0)
	got, pieces, err = replay(t, streamOf(t, "refused-at-once.sse"))
	if want := (core.ModelResponse{Model: testModel, Stop: "refused", Usage: used, CostMicros: micros}); err != nil || got != want || len(pieces) != 0 {
		t.Errorf("a refusal at once: %+v, %q, %v; want %+v", got, pieces, err, want)
	}
}

// "The model did not answer" is the same sentence for a bad credential, a rate limit, an
// overloaded vendor and a partition, and those want different responses from whoever
// reads the log.
func TestVendorFailuresAreNamed(t *testing.T) {
	const (
		credential = "model: vendor rejected the credential ("
		rateLimit  = "model: vendor rate limit ("
		overloaded = "model: vendor overloaded ("
		notFound   = "model: vendor has no such model ("
		refused    = "model: vendor refused the request ("
		other      = "model: vendor call failed ("
	)
	for _, c := range []struct {
		status int
		kind   string
		want   string
	}{
		{401, "authentication_error", credential}, {403, "permission_error", credential}, {429, "rate_limit_error", rateLimit},
		{529, "overloaded_error", overloaded}, {404, "not_found_error", notFound}, {400, "invalid_request_error", refused},
		{500, "api_error", other}, {402, "billing_error", other}, {504, "timeout_error", other},
		// The type is asked first, and the status when the type is none that is known.
		{500, "overloaded_error", overloaded}, {401, "a_new_error", credential}, {403, "", credential}, {404, "", notFound},
		{429, "", rateLimit}, {529, "", overloaded}, {400, "", refused}, {413, "request_too_large", refused}, {500, "", other},
	} {
		v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
			w.Header().Set("Request-Id", "req_01example")
			refuseCall(w, c.status, c.kind, "PLANTED-SENTENCE of the vendor's")
		})
		got, err := adapter(t, v.config()).Stream(context.Background(), asking(), nil)
		if err == nil || !strings.HasPrefix(err.Error(), c.want) || !strings.HasSuffix(err.Error(), ", request req_01example)") ||
			strings.Contains(err.Error(), "PLANTED") || got != (core.ModelResponse{}) {
			t.Errorf("%d %q: %+v, %v; want %s…", c.status, c.kind, got, err, c.want)
		}
	}

	// In the middle of a stream the status is the stream's, and only the type says what went wrong.
	for kind, want := range map[string]string{
		"overloaded_error": overloaded, "rate_limit_error": rateLimit, "api_error": other, "a_new_error": other,
	} {
		body := strings.Replace(streamOf(t, "overloaded-midway.sse"), "overloaded_error", kind, 1)
		got, pieces, err := replay(t, body)
		if err == nil || !strings.HasPrefix(err.Error(), want) || !slices.Equal(pieces, []string{"Take one"}) ||
			got != (core.ModelResponse{Model: testModel, Usage: begun, CostMicros: begunMicros}) {
			t.Errorf("%s in mid-stream: %+v, %q, %v; want %s…", kind, got, pieces, err, want)
		}
	}
}

// The vendor's message may quote the request it rejected, and that request carries a
// member's words. What the SDK makes of a failure prints that message, and the address.
func TestAVendorErrorDoesNotCarryTheMemberTurn(t *testing.T) {
	const spoken = "something a member said out loud"
	ask := func(cfg Config) error {
		t.Helper()
		_, err := adapter(t, cfg).Stream(context.Background(), asking(func(r *core.ModelRequest) { r.Conversation[0].Text = spoken }), nil)
		if err == nil {
			t.Fatal("expected an error")
		}
		return err
	}
	holds := func(name string, err error, address string) {
		t.Helper()
		for _, plant := range []string{spoken, "PLANTED", "planted", strings.TrimPrefix(address, "http://"), "/v1/messages"} {
			if strings.Contains(err.Error(), plant) {
				t.Errorf("%s: the error carries %q: %q", name, plant, err)
			}
		}
		if !strings.HasPrefix(err.Error(), "model: ") {
			t.Errorf("%s: %q does not say where it is from", name, err)
		}
	}

	v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
		w.Header().Set("Request-Id", "planted: "+spoken)
		refuseCall(w, 400, "invalid_request_error", "prompt was rejected: "+spoken)
	})
	err := ask(v.config())
	holds("a request refused", err, v.server.URL)
	if !strings.HasSuffix(err.Error(), "request unknown)") {
		t.Errorf("an identifier that is none is repeated: %q", err)
	}
	for _, name := range []string{"overloaded-midway.sse", "not-json.sse", "error-not-json.sse"} {
		body := strings.ReplaceAll(streamOf(t, name), "PLANTED-SENTENCE", "PLANTED-SENTENCE "+spoken)
		v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) { writeEvents(w, body) })
		holds(name, ask(v.config()), v.server.URL)
	}

	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	cfg := v.config()
	cfg.Endpoint = closed.URL
	holds("nothing listening", ask(cfg), closed.URL)
}

// TestStreamHonoursCancellation: when the member leaves, the outbound call returns rather
// than continuing to hold a stream open.
func TestStreamHonoursCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	v := newVendor(t, "a plain reply.")
	if _, err := adapter(t, v.config()).Stream(ctx, asking(), nil); !errors.Is(err, context.Canceled) || !strings.HasPrefix(err.Error(), "model: ") || v.calls() != 0 {
		t.Fatalf("a cancelled context must stop the model call; got %v after %d calls", err, v.calls())
	}

	// quiet is a vendor that says one piece and then nothing, until its caller has gone.
	quiet := func(gone chan struct{}) *vendor {
		v := &vendor{}
		v.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeEvents(w, streamOf(t, "cut-midway.sse"))
			w.(http.Flusher).Flush()
			select {
			case <-r.Context().Done():
				close(gone)
			case <-time.After(10 * time.Second):
			}
		}))
		t.Cleanup(v.server.Close)
		return v
	}
	left := func(name string, gone chan struct{}, since time.Time) {
		t.Helper()
		if took := time.Since(since); took > time.Second {
			t.Errorf("%s: the call came back after %v", name, took)
		}
		select {
		case <-gone:
		case <-time.After(5 * time.Second):
			t.Errorf("%s: the connection was left open", name)
		}
	}
	partial := core.ModelResponse{Model: testModel, Usage: begun, CostMicros: begunMicros}

	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	gone, at := make(chan struct{}), time.Time{}
	got, err := adapter(t, quiet(gone).config()).Stream(ctx, asking(), func(core.ModelChunk) error {
		if at.IsZero() {
			at = time.Now()
			cancel()
		}
		return nil
	})
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrCutOff) || got != partial {
		t.Errorf("a cancel after the first piece: %+v, %v", got, err)
	}
	left("a cancel", gone, at)

	// A call whose caller set no limit ends at the adapter's own.
	gone = make(chan struct{})
	a := adapter(t, quiet(gone).config())
	if a.limit != 5*time.Minute {
		t.Errorf("a call may take %v, want five minutes", a.limit)
	}
	a.limit, at = 200*time.Millisecond, time.Now()
	if got, err := a.Stream(context.Background(), asking(), nil); !errors.Is(err, context.DeadlineExceeded) || got != partial {
		t.Errorf("a stream that goes quiet: %+v, %v", got, err)
	}
	left("a quiet stream", gone, at)

	// An error from emit closes the stream as well.
	stop := errors.New("the listener has gone")
	gone, at = make(chan struct{}), time.Now()
	if got, err := adapter(t, quiet(gone).config()).Stream(context.Background(), asking(), func(core.ModelChunk) error { return stop }); err != stop || got != partial {
		t.Errorf("an error from emit: %+v, %v", got, err)
	}
	left("an error from emit", gone, at)
}

func TestAnEmitErrorIsReturned(t *testing.T) {
	stop := errors.New("the listener has gone")
	n := 0
	v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) { writeEvents(w, streamOf(t, "reply.sse")) })
	got, err := adapter(t, v.config()).Stream(context.Background(), asking(), func(core.ModelChunk) error {
		if n++; n == 2 {
			return stop
		}
		return nil
	})
	if err != stop || n != 2 {
		t.Fatalf("emit's error was not returned as it is, or emit was called again; got %v after %d", err, n)
	}
	if want := (core.ModelResponse{Model: testModel, Usage: begun, CostMicros: begunMicros}); got != want {
		t.Errorf("the response is %+v, want %+v", got, want)
	}
}

// The SDK tries twice more before a reply has begun, and never once it has.
func TestACallIsTriedThreeTimes(t *testing.T) {
	v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
		w.Header().Set("Retry-After-Ms", "1")
		w.WriteHeader(http.StatusInternalServerError)
	})
	if _, err := adapter(t, v.config()).Stream(context.Background(), asking(), nil); err == nil || v.calls() != 3 {
		t.Errorf("a vendor that fails: %v after %d calls, want three", err, v.calls())
	}

	// One that asks for a longer pause than a member would wait is not tried again.
	for header, wait := range map[string]string{
		"Retry-After": "600", "Retry-After-Ms": "600000", "retry-after": time.Now().Add(time.Hour).UTC().Format(http.TimeFormat),
	} {
		v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
			w.Header().Set(header, wait)
			w.WriteHeader(http.StatusTooManyRequests)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err := adapter(t, v.config()).Stream(ctx, asking(), nil)
		cancel()
		if err == nil || !strings.HasPrefix(err.Error(), "model: vendor rate limit (") || v.calls() != 1 {
			t.Errorf("%s: %s: %v after %d calls, want the rate limit after one", header, wait, err, v.calls())
		}
	}
}

// recording is the reply a live run keeps (live_test.go).
const recording = "recorded.sse"

// TestTheRecordedReply serves the vendor's own bytes, once the live test has been run with
// -record. The hand-made streams keep their planted events, so it takes the place of none.
func TestTheRecordedReply(t *testing.T) {
	if _, err := os.Stat(filepath.Join("testdata", recording)); errors.Is(err, os.ErrNotExist) {
		return // nothing has been recorded: testdata/README.md
	}
	got, pieces, err := replay(t, streamOf(t, recording))
	if err != nil || got.Stop != core.StopEnd || got.Text == "" || strings.Join(pieces, "") != got.Text {
		t.Errorf("the recorded reply: %+v in %q, %v", got, pieces, err)
	}
}
