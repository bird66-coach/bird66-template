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

// testModel is the identifier the tests configure and the fake vendor answers as.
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
		writeMessage(w, reply, "end_turn")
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
		Vendor:       "anthropic",
		Endpoint:     v.server.URL,
		APIKey:       "test-credential",
		DefaultModel: testModel,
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

func writeMessage(w http.ResponseWriter, text, stopReason string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":          "msg_test",
		"type":        "message",
		"role":        "assistant",
		"model":       testModel,
		"content":     []map[string]any{{"type": "text", "text": text}},
		"stop_reason": stopReason,
		"usage":       map[string]any{"input_tokens": 1, "output_tokens": 1},
	})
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

// The model and the token bound are configuration, and configuration only matters if it
// is what actually goes on the wire.
func TestModelAndBoundAreTheConfiguredOnes(t *testing.T) {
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

// A request that names no model goes to the configured default. The fake vendor answers
// with its own identifier whatever was sent, so only the request body can show this.
func TestARequestWithNoModelGoesToTheDefault(t *testing.T) {
	v := newVendor(t, "a plain reply.")
	cfg := v.config()
	cfg.DefaultModel = "default-model-under-test"
	a, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if _, err := a.Stream(context.Background(), core.ModelRequest{
		Conversation: []core.Exchange{{Member: true, Text: "x"}},
		MaxTokens:    256,
	}, nil); err != nil {
		t.Fatalf("Stream: %v", err)
	}

	if got := v.lastRequest(t)["model"]; got != cfg.DefaultModel {
		t.Errorf("model = %v, want the default %q", got, cfg.DefaultModel)
	}
}

// A vendor-side refusal arrives as a 200, so the reply must be read only after the stop
// reason has been looked at. Nothing spoken is the honest outcome, a hold, and not an
// error to log as a failure. Nothing is emitted either.
func TestARefusalSpeaksNothing(t *testing.T) {
	v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
		writeMessage(w, "I can't help with that.", "refusal")
	})
	a, err := New(v.config())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var collect collector
	got, err := a.Stream(context.Background(), core.ModelRequest{
		Model: testModel, Conversation: []core.Exchange{{Member: true, Text: "x"}}, MaxTokens: 256,
	}, collect.emit)
	if err != nil {
		t.Fatalf("a refusal is not a transport failure: %v", err)
	}
	if got.Text != "" {
		t.Fatalf("a refused turn speaks nothing; got %q", got.Text)
	}
	if len(collect.chunks) != 0 {
		t.Fatalf("a refused turn emits nothing; got %v", collect.chunks)
	}
}

// "The model did not answer" is the same sentence for a bad credential, a rate limit, an
// overloaded vendor and a partition, and those want different responses from whoever
// reads the log.
func TestVendorFailuresAreNamed(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   string
	}{
		{401, "credential"},
		{429, "rate limit"},
		{529, "overloaded"},
	} {
		v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
			w.WriteHeader(tc.status)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"type":  "error",
				"error": map[string]any{"type": "error", "message": "vendor said no"},
			})
		})
		a, err := New(v.config())
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		_, err = a.Stream(context.Background(), core.ModelRequest{
			Model: testModel, Conversation: []core.Exchange{{Member: true, Text: "x"}}, MaxTokens: 256,
		}, nil)
		if err == nil {
			t.Fatalf("status %d: expected an error", tc.status)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("status %d: error %q does not name the cause %q", tc.status, err, tc.want)
		}
	}
}

// The vendor's message may quote the request it rejected, and that request carries a
// member's words. The status and the request identifier are what may be named.
func TestAVendorErrorDoesNotCarryTheMemberTurn(t *testing.T) {
	const spoken = "something a member said out loud"

	v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
		w.WriteHeader(400)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"type": "error",
			"error": map[string]any{
				"type":    "invalid_request_error",
				"message": "prompt was rejected: " + spoken,
			},
		})
	})
	a, err := New(v.config())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = a.Stream(context.Background(), core.ModelRequest{
		Model: testModel, Conversation: []core.Exchange{{Member: true, Text: spoken}}, MaxTokens: 256,
	}, nil)
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), spoken) {
		t.Fatalf("the error repeats the member's words: %q", err)
	}
}

// A server that cannot answer must not accept a session and discover it mid-turn.
func TestAMissingCredentialFailsAtConstruction(t *testing.T) {
	cfg := Config{Vendor: "anthropic", DefaultModel: testModel}
	if _, err := New(cfg); !errors.Is(err, ErrNoCredential) {
		t.Fatalf("expected ErrNoCredential, got %v", err)
	}
}
