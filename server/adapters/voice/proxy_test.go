package voice

import (
	"net/http"
	"testing"
)

func TestTheVoiceTransportIgnoresProxyVariables(t *testing.T) {
	c, err := New(Config{Endpoint: "http://127.0.0.1:9", Voice: "stock"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	tr, ok := c.http.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("the voice adapter's transport is %T, not *http.Transport", c.http.Transport)
	}
	if tr.Proxy != nil {
		t.Fatal("the voice adapter's transport routes through a proxy variable")
	}
}
