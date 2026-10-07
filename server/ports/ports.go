// Package ports declares the three seams a vendor plugs into: the model, the voice and
// the pack loader. Each signature uses only core's types.
package ports

import (
	"context"

	"mentor.example/server/core"
)

// Model is the model seam.
type Model interface {
	// Stream makes one call. It hands each piece of the reply to emit as it arrives,
	// and returns the whole reply when the call ends. An error from emit ends the call.
	Stream(ctx context.Context, req core.ModelRequest, emit func(core.ModelChunk) error) (core.ModelResponse, error)
	Capabilities() core.ModelCapabilities
}

// Voice is the voice seam: one interface with a speak and a listen capability set.
type Voice interface {
	Speak(ctx context.Context, sentence string) ([]byte, error)
	Capabilities() core.VoiceCapabilities
}

// PackLoader is the pack seam.
type PackLoader interface {
	Load() (core.Pack, error)
}
