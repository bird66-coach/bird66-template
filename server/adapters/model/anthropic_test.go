package model

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"mentor.example/server/core"
)

// testModel is the identifier the tests ask for and the fake vendor answers as.
const testModel = "claude-opus-5-5"

// vendor is a stand-in for the model vendor, reached the way the real one is.
//
// It sits on the other side of the wire: the request is built, serialised and sent by the
// same code that talks to the vendor, so the assertions below are about what actually
// leaves this process.
type vendor struct {
	server *httptest.Server

	mu       sync.Mutex
	requests []map[string]any
}

// newVendor starts a fake vendor. `reply` is the assistant text it answers with.
func newVendor(t *testing.T, reply string) *vendor {
	t.Helper()
	return newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
		writeMessage(w, reply)
	})
}

func newVendorFunc(t *testing.T, handler func(w http.ResponseWriter, body map[string]any)) *vendor {
	t.Helper()

	v := &vendor{}
	v.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)

		v.mu.Lock()
		v.requests = append(v.requests, body)
		v.mu.Unlock()

		handler(w, body)
	}))
	t.Cleanup(v.server.Close)
	return v
}

func (v *vendor) config() Config {
	return Config{
		Vendor:   "anthropic",
		Endpoint: v.server.URL,
		APIKey:   "test-credential",
	}
}

func (v *vendor) lastRequest(t *testing.T) map[string]any {
	t.Helper()
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.requests) == 0 {
		t.Fatal("the vendor was never called")
	}
	return v.requests[len(v.requests)-1]
}

// calls is how many requests the vendor was sent.
func (v *vendor) calls() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return len(v.requests)
}

// writeEvents answers with a body of server-sent events, as it stands.
func writeEvents(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/event-stream")
	_, _ = w.Write([]byte(body))
}

// writeMessage streams a reply of one piece from testModel that ends well.
func writeMessage(w http.ResponseWriter, text string) { writeMessageAs(w, testModel, text) }

func writeMessageAs(w http.ResponseWriter, model, text string) {
	event := func(kind string, data map[string]any) string {
		data["type"] = kind
		body, _ := json.Marshal(data)
		return "event: " + kind + "\ndata: " + string(body) + "\n\n"
	}
	writeEvents(w, event("message_start", map[string]any{"message": map[string]any{
		"id": "msg_test", "type": "message", "role": "assistant", "model": model, "content": []any{},
		"usage": map[string]any{"input_tokens": 1, "output_tokens": 1},
	}})+
		event("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})+
		event("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": text}})+
		event("content_block_stop", map[string]any{"index": 0})+
		event("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn"}, "usage": map[string]any{"output_tokens": 1}})+
		event("message_stop", map[string]any{}))
}

// refuseCall answers with a vendor's error, and tells the client not to try again.
func refuseCall(w http.ResponseWriter, status int, kind, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Should-Retry", "false")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"type": "error", "error": map[string]any{"type": kind, "message": message}})
}

// asking is a request that is refused nowhere.
func asking(change ...func(*core.ModelRequest)) core.ModelRequest {
	req := core.ModelRequest{Model: testModel, Conversation: []core.Exchange{{Member: true, Text: "x"}}, MaxTokens: 256}
	for _, c := range change {
		c(&req)
	}
	return req
}

func adapter(t *testing.T, cfg Config) *Adapter {
	t.Helper()
	a, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return a
}

// TestNoToolsEverReachTheVendor asserts the no-tools rule against the wire.
//
// A generative tool that searches more than one website or database is a search service
// under the UK Online Safety Act, with the duties that follow. The guarantee wanted here
// is not "we did not enable web search" but "no tool field exists on the request at all",
// and the only place that can be checked is the body that leaves this process. A comment
// in the client cannot fail; this can.
func TestNoToolsEverReachTheVendor(t *testing.T) {
	v := newVendor(t, "a plain reply.")
	a, err := New(v.config())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if _, err := a.Stream(context.Background(), core.ModelRequest{
		Model:        testModel,
		System:       []core.Block{{Text: "system", Cache: true}},
		Conversation: []core.Exchange{{Member: true, Text: "the member said something"}},
		MaxTokens:    256,
	}, nil); err != nil {
		t.Fatalf("Stream: %v", err)
	}

	body := v.lastRequest(t)
	for _, field := range []string{"tools", "tool_choice", "mcp_servers"} {
		if _, present := body[field]; present {
			t.Errorf("the request carries %q; no tool capability of any kind may reach the vendor", field)
		}
	}
}

// The member's own words must reach the model. A placeholder once stood in for them, and
// it was invisible from the phone because a reply came back and played.
func TestThePromptCarriesTheMemberTurn(t *testing.T) {
	v := newVendor(t, "a plain reply.")
	a, err := New(v.config())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const spoken = "I keep putting it off"
	if _, err := a.Stream(context.Background(), core.ModelRequest{
		Model:        testModel,
		System:       []core.Block{{Text: "system instructions", Cache: true}},
		Conversation: []core.Exchange{{Member: true, Text: spoken}},
		MaxTokens:    256,
	}, nil); err != nil {
		t.Fatalf("Stream: %v", err)
	}

	body := v.lastRequest(t)
	encoded, _ := json.Marshal(body["messages"])
	if !strings.Contains(string(encoded), spoken) {
		t.Fatalf("the member's turn does not appear in the request messages: %s", encoded)
	}

	system, _ := json.Marshal(body["system"])
	if !strings.Contains(string(system), "system instructions") {
		t.Fatalf("the system prompt does not appear in the request: %s", system)
	}
}

// The model and the token bound are the request's, and that only matters if they are what
// actually goes on the wire.
func TestTheModelAndTheBoundAreTheRequests(t *testing.T) {
	v := newVendor(t, "a plain reply.")
	a, err := New(v.config())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if _, err := a.Stream(context.Background(), core.ModelRequest{
		Model:        testModel,
		Conversation: []core.Exchange{{Member: true, Text: "x"}},
		MaxTokens:    256,
	}, nil); err != nil {
		t.Fatalf("Stream: %v", err)
	}

	body := v.lastRequest(t)
	if body["model"] != testModel {
		t.Errorf("model = %v, want %q", body["model"], testModel)
	}
	if body["max_tokens"] != float64(256) {
		t.Errorf("max_tokens = %v, want 256", body["max_tokens"])
	}
}

// A server that cannot answer must not accept a session and discover it mid-turn.
func TestAMissingCredentialFailsAtConstruction(t *testing.T) {
	cfg := Config{Vendor: "anthropic"}
	if _, err := New(cfg); !errors.Is(err, ErrNoCredential) {
		t.Fatalf("expected ErrNoCredential, got %v", err)
	}
}
