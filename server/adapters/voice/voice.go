// Package voice is the voice adapter: it meets ports.Voice by speaking through the
// self-hosted voice service.
//
// The endpoint is configuration, so swapping or relocating the synthesiser is a
// configuration change and not a code change.
//
// What this package deliberately does not do:
//   - It does not mark the audio as machine-readable AI output. That machinery is not
//     built here.
//   - It does not know who the member is. Nothing member-identifying is sent to the
//     synthesiser: it receives a sentence of already-assembled text and nothing else.
//   - It does not filter. The output filter and the sentence-boundary truncation
//     interpose between the model and this package, at the sentence list the caller
//     passes in.
//   - It does not listen yet. It reports an empty listen capability set.
package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"mentor.example/server/core"
	"mentor.example/server/ports"
)

// Config is everything the synthesiser needs, and it is all configuration.
type Config struct {
	// Endpoint is the synthesiser's base URL. Local in dev, elsewhere later; the
	// difference is this string and nothing else.
	Endpoint string

	// Voice names the reference voice to clone. The default, "stock", is the template's
	// stock sample, voice/voices/stock.wav, whose licence is stock.LICENCE.md beside it.
	Voice string

	// Timeout bounds one sentence's synthesis. A synthesiser that never answers must not
	// hold a member's session open indefinitely.
	Timeout time.Duration
}

// Client synthesises speech.
type Client struct {
	cfg  Config
	http *http.Client
}

var _ ports.Voice = (*Client)(nil)

// Capabilities reports the voice seam's two capability sets. Neither direction declares a
// capability yet, so both are empty.
func (c *Client) Capabilities() core.VoiceCapabilities { return core.VoiceCapabilities{} }

// New builds a client. It fails rather than starting with an unusable configuration.
func New(cfg Config) (*Client, error) {
	if cfg.Endpoint == "" {
		return nil, fmt.Errorf("voice: endpoint is required")
	}
	if cfg.Voice == "" {
		return nil, fmt.Errorf("voice: voice is required")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	// The client ignores the proxy variables, so a call goes to the configured host and
	// nowhere else.
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout, Transport: newTransport()}}, nil
}

// newTransport is the default transport with the proxy variables ignored.
func newTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil
	return t
}

// Speak synthesises one sentence and returns the audio.
//
// The context is the member's request context and is honoured rather than accepted: when
// the member hangs up, an in-flight synthesis is abandoned rather than completed into a
// void. Nothing is left listening, and that is satisfied by the request returning, not by
// a comment saying it does.
func (c *Client) Speak(ctx context.Context, sentence string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if sentence == "" {
		return nil, fmt.Errorf("voice: nothing to speak")
	}

	body, err := json.Marshal(map[string]string{"text": sentence, "voice": c.cfg.Voice})
	if err != nil {
		return nil, fmt.Errorf("voice: encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.Endpoint+"/v1/speak", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("voice: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("voice: synthesise: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("voice: synthesiser returned %d: %s", resp.StatusCode, bytes.TrimSpace(detail))
	}

	audio, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("voice: read audio: %w", err)
	}
	if len(audio) == 0 {
		return nil, fmt.Errorf("voice: synthesiser returned no audio")
	}
	return audio, nil
}
