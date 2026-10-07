package voice

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestSpeakAbandonsAnInFlightSynthesisOnDisconnect is this package's half of the rule that nothing is left listening.
//
// When the member closes the app, the request context is cancelled and an in-flight
// synthesis must be abandoned rather than waited out. Here the synthesiser never answers:
// the only thing that can end the call is the cancellation, so a prompt return is the
// proof.
//
// Note what this does NOT claim. The synthesiser on the far side may still finish the
// work — an HTTP client abort does not reliably reach a remote handler, and this was
// verified rather than assumed. The rule is a statement about this process: nothing here is
// left listening, no goroutine waits, no audio is queued for a member who has gone. A
// vendor completing work we no longer read is a cost question, not a listening one.
func TestSpeakAbandonsAnInFlightSynthesisOnDisconnect(t *testing.T) {
	entered := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		// Never answers of its own accord. The release is bounded only so the test
		// server can shut down: a client abort does not reliably reach a remote
		// handler, which is the very asymmetry this test exists to be honest about.
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	defer srv.Close()

	c, err := New(Config{Endpoint: srv.URL, Voice: "stock", Timeout: time.Minute})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-entered
		cancel() // the member closes the app mid-sentence
	}()

	start := time.Now()
	_, err = c.Speak(ctx, "this sentence is never synthesised.")
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Speak did not abandon on cancellation; got err=%v", err)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("Speak took %s to abandon; the member had already gone", elapsed)
	}
}

func TestSpeakRefusesAnUnusableConfiguration(t *testing.T) {
	if _, err := New(Config{Voice: "v"}); err == nil {
		t.Fatal("an endpoint-less synthesiser was accepted")
	}
	if _, err := New(Config{Endpoint: "http://x"}); err == nil {
		t.Fatal("a voice-less synthesiser was accepted")
	}
}

func TestSpeakSurfacesASynthesiserFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "model not loaded", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, Voice: "stock", Timeout: time.Minute})
	if _, err := c.Speak(context.Background(), "hello."); err == nil {
		t.Fatal("a failing synthesiser reported success")
	}
}

func TestSpeakRejectsEmptyAudio(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK) // 200 with nothing in it
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, Voice: "stock", Timeout: time.Minute})
	if _, err := c.Speak(context.Background(), "hello."); err == nil {
		t.Fatal("silence was accepted as speech; the member would hear a gap and no error would be logged")
	}
}

func TestCapabilitiesReportsTheZeroValue(t *testing.T) {
	c, err := New(Config{Endpoint: "http://127.0.0.1:1", Voice: "stock"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got := c.Capabilities()
	if len(got.Speak) != 0 || len(got.Listen) != 0 {
		t.Fatalf("the voice adapter declares no capability yet; got %+v", got)
	}
}
