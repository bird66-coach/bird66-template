package model

import (
	"context"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"mentor.example/server/core"
)

// recordingVendor is a fake vendor that keeps each request's header.
func recordingVendor(t *testing.T) (*vendor, func() []http.Header) {
	t.Helper()
	var mu sync.Mutex
	var headers []http.Header
	v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
		writeMessage(w, "a reply.", "end_turn")
	})
	inner := v.server.Config.Handler
	v.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		headers = append(headers, r.Header.Clone())
		mu.Unlock()
		inner.ServeHTTP(w, r)
	})
	return v, func() []http.Header {
		mu.Lock()
		defer mu.Unlock()
		return append([]http.Header(nil), headers...)
	}
}

func callOnce(t *testing.T, cfg Config) {
	t.Helper()
	a, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := a.Stream(context.Background(), core.ModelRequest{
		Model:        testModel,
		Conversation: []core.Exchange{{Member: true, Text: "hello"}},
		MaxTokens:    16,
	}, nil); err != nil {
		t.Fatalf("Stream: %v (the call did not reach the configured server)", err)
	}
}

// (i) A base URL and a key planted in the environment do not move or change a call.
func TestTheSDKTakesNoAddressOrKeyFromTheEnvironment(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	closed := "http://" + ln.Addr().String()
	ln.Close()
	t.Setenv("ANTHROPIC_BASE_URL", closed)
	t.Setenv("ANTHROPIC_API_KEY", "planted-environment-credential")

	v, headers := recordingVendor(t)
	callOnce(t, v.config())
	h := headers()
	if len(h) == 0 {
		t.Fatal("the configured server was not called")
	}
	if got := h[len(h)-1].Get("X-Api-Key"); got != "test-credential" {
		t.Errorf("the call carried key %q, not the configured one", got)
	}
}

// (ii) The extra-headers variable does not reach a call. Without the opt-out the SDK reads
// that variable only when it finds no key or profile first, so this case clears them.
func TestTheSDKTakesNoHeaderFromTheEnvironment(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "")
	t.Setenv("ANTHROPIC_PROFILE", "")
	t.Setenv("ANTHROPIC_CONFIG_DIR", t.TempDir())
	t.Setenv("ANTHROPIC_CUSTOM_HEADERS", "X-Planted: LOGSCAN-HEADER-0001")

	v, headers := recordingVendor(t)
	callOnce(t, v.config())
	h := headers()
	if len(h) == 0 {
		t.Fatal("the configured server was not called")
	}
	if got := h[len(h)-1].Get("X-Planted"); got != "" {
		t.Errorf("the call carried the planted header %q from the environment", got)
	}
}

func TestTheModelTransportIgnoresProxyVariables(t *testing.T) {
	a, err := New(Config{Vendor: "anthropic", APIKey: "test-credential", DefaultModel: testModel})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	tr, ok := a.http.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("the model adapter's transport is %T, not *http.Transport", a.http.Transport)
	}
	if tr.Proxy != nil {
		t.Error("the model adapter's transport routes through a proxy variable")
	}
	if tr.ResponseHeaderTimeout != 10*time.Minute {
		t.Errorf("ResponseHeaderTimeout = %v, want ten minutes", tr.ResponseHeaderTimeout)
	}
}

// countingTransport counts the requests that pass through it.
type countingTransport struct {
	mu   sync.Mutex
	n    int
	next http.RoundTripper
}

func (c *countingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
	return c.next.RoundTrip(r)
}

// The vendor client sends through the client New built, the one whose transport ignores the
// proxy variables, and not a default client of the SDK's own.
func TestTheVendorCallGoesThroughTheAdaptersClient(t *testing.T) {
	v, headers := recordingVendor(t)
	a, err := New(v.config())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	counting := &countingTransport{next: a.http.Transport}
	a.http.Transport = counting
	if _, err := a.Stream(context.Background(), core.ModelRequest{
		Model:        testModel,
		Conversation: []core.Exchange{{Member: true, Text: "hello"}},
		MaxTokens:    16,
	}, nil); err != nil {
		t.Fatalf("Stream: %v", err)
	}
	if len(headers()) == 0 {
		t.Fatal("control: the configured server was not called")
	}
	counting.mu.Lock()
	defer counting.mu.Unlock()
	if counting.n == 0 {
		t.Error("the call did not go through the adapter's own client")
	}
}
