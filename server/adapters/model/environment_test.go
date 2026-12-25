package model

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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
		writeMessage(w, "a reply.")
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

// (i) Every variable the SDK's default client reads at v1.75.0, planted at once, does not
// move or change a call. A second call reads the profile and the federation settings, which
// the default client asks only when it finds no key.
func TestTheSDKTakesNoAddressOrKeyFromTheEnvironment(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	closed := "http://" + ln.Addr().String()
	ln.Close()
	const plant = "planted-environment-value"
	dir := t.TempDir()
	token := filepath.Join(dir, "token")
	if err := os.WriteFile(token, []byte(plant), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{
		"ANTHROPIC_BASE_URL": closed, "ANTHROPIC_API_KEY": plant, "ANTHROPIC_AUTH_TOKEN": plant,
		"ANTHROPIC_PROFILE": plant, "ANTHROPIC_CONFIG_DIR": dir, "XDG_CONFIG_HOME": dir, "APPDATA": dir,
		"ANTHROPIC_WEBHOOK_SIGNING_KEY": plant, "ANTHROPIC_CUSTOM_HEADERS": "X-Planted: " + plant,
		"ANTHROPIC_ORGANIZATION_ID": plant, "ANTHROPIC_WORKSPACE_ID": plant, "ANTHROPIC_FEDERATION_RULE_ID": plant,
		"ANTHROPIC_SERVICE_ACCOUNT_ID": plant, "ANTHROPIC_SCOPE": plant,
		"ANTHROPIC_IDENTITY_TOKEN": plant, "ANTHROPIC_IDENTITY_TOKEN_FILE": token,
	} {
		t.Setenv(name, value)
	}

	v, headers := recordingVendor(t)
	callOnce(t, v.config())
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "")
	callOnce(t, v.config())
	h := headers()
	if len(h) != 2 {
		t.Fatalf("the configured server was called %d times, want twice", len(h))
	}
	for _, sent := range h {
		if got := sent.Get("X-Api-Key"); got != "test-credential" {
			t.Errorf("the call carried key %q, not the configured one", got)
		}
		for name, values := range sent {
			if strings.Contains(strings.Join(values, " "), plant) {
				t.Errorf("the call carried a planted value in %s", name)
			}
		}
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
	a, err := New(Config{Vendor: "anthropic", APIKey: "test-credential"})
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
	if tr.ResponseHeaderTimeout != 60*time.Second {
		t.Errorf("ResponseHeaderTimeout = %v, want sixty seconds", tr.ResponseHeaderTimeout)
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
